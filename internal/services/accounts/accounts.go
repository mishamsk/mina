package accounts

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/mishamsk/mina/internal/services"
	"github.com/mishamsk/mina/internal/services/values"
	"github.com/mishamsk/mina/internal/x/fuzzyrank"
	"github.com/mishamsk/mina/internal/x/refcache"
)

// AccountType identifies how an account participates in accounting semantics.
type AccountType string

const (
	AccountTypeOwned  AccountType = "owned"
	AccountTypeParty  AccountType = "party"
	AccountTypeFlow   AccountType = "flow"
	AccountTypeSystem AccountType = "system"
)

// ValidAccountType reports whether value is a supported account type.
func ValidAccountType(value AccountType) bool {
	switch value {
	case AccountTypeOwned, AccountTypeParty, AccountTypeFlow, AccountTypeSystem:
		return true
	default:
		return false
	}
}

// Account is a hierarchical financial account or counterparty.
type Account struct {
	ID                    int64
	FQN                   string
	DisplayLabel          string
	DisplayLabelOverride  *string
	AccountType           AccountType
	IsHidden              bool
	IsFeatured            bool
	Deletable             *bool
	HasCreditLimitHistory *bool
	Currency              *string
	ExternalID            *string
	ExternalSystem        *string
	ParentFQN             *string
	Name                  string
	Level                 int
	CreatedAt             time.Time
	UpdatedAt             time.Time
	TombstonedAt          *time.Time
}

// AccountBalance is one server-computed account balance row for a currency.
type AccountBalance struct {
	AccountID          int64
	Currency           string
	CurrentBalance     values.Decimal
	CurrentBalanceBase values.Decimal
	PostedBalance      values.Decimal
	UnconvertedCount   int64
}

// CreateInput contains fields for creating an account.
type CreateInput struct {
	FQN            string
	DisplayLabel   *string
	AccountType    AccountType
	IsHidden       bool
	IsFeatured     bool
	Currency       *string
	ExternalID     *string
	ExternalSystem *string
}

// OptionalStringUpdate carries a nullable string field for partial updates.
type OptionalStringUpdate = services.OptionalStringUpdate

// UpdateInput contains mutable account fields.
type UpdateInput struct {
	AccountType    *AccountType
	DisplayLabel   OptionalStringUpdate
	Currency       OptionalStringUpdate
	IsHidden       *bool
	IsFeatured     *bool
	ExternalID     OptionalStringUpdate
	ExternalSystem OptionalStringUpdate
}

// ListOptions controls account list visibility.
type ListOptions struct {
	IncludeHidden     bool
	IncludeTombstoned bool
	AccountTypes      []AccountType
	IsFeatured        *bool
	Query             string
	List              services.ListOptions
}

// BalanceListOptions controls balance account aggregation filters.
type BalanceListOptions struct {
	IncludeHidden bool
	AccountIDs    []int64
}

// ReferenceOptions controls account reference validation.
type ReferenceOptions struct {
	// AllowHidden permits hidden active accounts as valid write references.
	AllowHidden bool
}

// Reference is the account data needed to validate write references and classify transactions.
type Reference struct {
	ID                   int64
	FQN                  string
	DisplayLabelOverride *string
	AccountType          AccountType
	IsHidden             bool
	Currency             *string
	ExternalID           *string
}

// RecordReference identifies the account and currency of a record write.
type RecordReference struct {
	AccountID int64
	Currency  string
}

// ActiveUsage reports active resources that reference an account.
type ActiveUsage struct {
	JournalRecords             bool
	TransactionTemplateRecords bool
	RecurringDefinitionRecords bool
	CreditLimitHistory         bool
}

// HasActiveDependents reports whether any active resource references the account.
func (u ActiveUsage) HasActiveDependents() bool {
	return u.JournalRecords || u.TransactionTemplateRecords || u.RecurringDefinitionRecords || u.CreditLimitHistory
}

// Repository persists account state.
type Repository interface {
	Create(context.Context, CreateInput) (Account, error)
	Get(context.Context, int64, bool) (Account, error)
	List(context.Context, ListOptions) (services.PaginatedList[Account], error)
	ListBalances(context.Context, BalanceListOptions) ([]AccountBalance, error)
	UpdateMutable(context.Context, int64, UpdateInput) (Account, error)
	RestructureFQNs(context.Context, string, string) (int64, error)
	SetHiddenByPath(context.Context, string, bool) error
	ActiveUsage(context.Context, []int64) (map[int64]ActiveUsage, error)
	HasActiveRecordCurrencyConflict(context.Context, int64, string) (bool, error)
	Tombstone(context.Context, int64) error
}

// ReferenceCoordinator coordinates reference mutations with dependent writes.
type ReferenceCoordinator interface {
	WithExclusiveLease(context.Context, func(context.Context) error) error
}

// TypeChangeValidator verifies that changing an account type preserves the
// validity of active transactions that reference the account.
type TypeChangeValidator interface {
	ValidateAccountTypeChange(context.Context, int64, AccountType) error
}

// Service owns account use cases and validation.
type Service struct {
	repo                   Repository
	refs                   ReferenceCoordinator
	typeChangeValidator    TypeChangeValidator
	searchTransactionFacts SearchTransactionFacts
	cache                  *refcache.Dictionary[int64, accountReferenceState]
}

// NewService creates an account service backed by repo.
func NewService(repo Repository, refs ReferenceCoordinator) *Service {
	service := &Service{repo: repo, refs: refs}
	service.cache = refcache.NewDictionary(service.loadReferenceCache)
	return service
}

// SetTypeChangeValidator connects account type changes to transaction semantic validation.
func (s *Service) SetTypeChangeValidator(validator TypeChangeValidator) {
	s.typeChangeValidator = validator
}

// Create validates and creates an account.
func (s *Service) Create(ctx context.Context, input CreateInput) (Account, error) {
	if err := services.ValidateFQN(input.FQN); err != nil {
		return Account{}, err
	}
	if !ValidAccountType(input.AccountType) {
		return Account{}, services.InvalidRequest("account_type must be one of owned, party, flow, or system")
	}
	if input.AccountType == AccountTypeSystem || services.FQNAtOrUnder(input.FQN, "system") {
		return Account{}, services.InvalidRequest("system accounts are installed and managed by Mina")
	}
	if err := validateCurrency(input.Currency); err != nil {
		return Account{}, err
	}
	if err := services.ValidateDisplayLabel(input.DisplayLabel); err != nil {
		return Account{}, err
	}
	if err := validateExternalIdentifiers(input.ExternalID, input.ExternalSystem); err != nil {
		return Account{}, err
	}

	var account Account
	if err := s.refs.WithExclusiveLease(ctx, func(ctx context.Context) error {
		if err := s.ensureFQNAvailable(ctx, input.FQN); err != nil {
			return err
		}

		created, err := s.repo.Create(ctx, input)
		if errors.Is(err, services.ErrConflict) {
			return services.Conflict("active account fqn already exists")
		}
		if err != nil {
			return err
		}

		s.cacheActiveReference(created)
		account = created
		return nil
	}); err != nil {
		return Account{}, err
	}

	return withEffectiveDisplayLabel(account), nil
}

// ValidateActiveReferences returns active account references keyed by ID.
//
// Hidden active accounts are rejected unless opts.AllowHidden is true.
// Missing, tombstoned, hidden-disallowed, and non-positive IDs return
// services.ErrInvalidReference.
func (s *Service) ValidateActiveReferences(ctx context.Context, ids []int64, opts ReferenceOptions) (map[int64]Reference, error) {
	uniqueIDs := deduplicateIDs(ids)
	if len(uniqueIDs) == 0 {
		return map[int64]Reference{}, nil
	}

	states, err := s.cache.GetMany(ctx, uniqueIDs)
	if err != nil {
		return nil, err
	}

	refs := make(map[int64]Reference, len(uniqueIDs))
	for _, id := range uniqueIDs {
		state, ok := states[id]
		if !ok || !state.active || (!opts.AllowHidden && state.reference.IsHidden) {
			return nil, services.ErrInvalidReference
		}
		refs[id] = state.reference
	}

	return refs, nil
}

// ValidateActiveReference returns one active account reference.
//
// Hidden active accounts are rejected unless opts.AllowHidden is true.
func (s *Service) ValidateActiveReference(ctx context.Context, id int64, opts ReferenceOptions) (Reference, error) {
	refs, err := s.ValidateActiveReferences(ctx, []int64{id}, opts)
	if err != nil {
		return Reference{}, err
	}

	return refs[id], nil
}

// ValidateActiveRecordReferences validates active account references and
// enforces every referenced single-currency account's record currency.
func (s *Service) ValidateActiveRecordReferences(
	ctx context.Context,
	records []RecordReference,
	opts ReferenceOptions,
) (map[int64]Reference, error) {
	ids := make([]int64, 0, len(records))
	for _, record := range records {
		ids = append(ids, record.AccountID)
	}
	refs, err := s.ValidateActiveReferences(ctx, ids, opts)
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		ref := refs[record.AccountID]
		if ref.Currency != nil && record.Currency != *ref.Currency {
			return nil, services.InvalidRequest(
				"record currency must match single-currency account " + ref.FQN + " (" + *ref.Currency + ")",
			)
		}
	}

	return refs, nil
}

// ActiveReferenceByFQN returns one active account reference by exact FQN.
//
// Hidden active accounts are rejected unless opts.AllowHidden is true.
func (s *Service) ActiveReferenceByFQN(ctx context.Context, fqn string, opts ReferenceOptions) (Reference, error) {
	states, err := s.cache.Snapshot(ctx)
	if err != nil {
		return Reference{}, err
	}
	for _, state := range states {
		if state.active && state.reference.FQN == fqn && (opts.AllowHidden || !state.reference.IsHidden) {
			return state.reference, nil
		}
	}
	return Reference{}, services.ErrInvalidReference
}

// InvalidateReferenceCache forces the next reference validation to reload references.
func (s *Service) InvalidateReferenceCache() {
	s.cache.Invalidate()
}

// Get returns an account by ID.
func (s *Service) Get(ctx context.Context, id int64, includeTombstoned bool) (Account, error) {
	if id <= 0 {
		return Account{}, services.InvalidRequest("account_id must be positive")
	}

	account, err := s.repo.Get(ctx, id, includeTombstoned)
	if errors.Is(err, services.ErrNotFound) {
		return Account{}, services.NotFound("account not found")
	}
	if err != nil {
		return Account{}, err
	}

	return withEffectiveDisplayLabel(account), nil
}

// List returns accounts using default visibility rules unless explicitly overridden.
func (s *Service) List(ctx context.Context, opts ListOptions) (services.PaginatedList[Account], error) {
	for _, accountType := range opts.AccountTypes {
		if !ValidAccountType(accountType) {
			return services.PaginatedList[Account]{}, services.InvalidRequest("account_type must be one of owned, party, flow, or system")
		}
	}

	requestedList := opts.List
	if opts.Query != "" {
		opts.List = opts.List.Unpaged()
	}
	list, err := s.repo.List(ctx, opts)
	if err != nil {
		return services.PaginatedList[Account]{}, err
	}
	for index := range list.Items {
		list.Items[index] = withEffectiveDisplayLabel(list.Items[index])
	}
	if opts.Query != "" {
		list = services.Page(filterAccountsByQuery(list.Items, opts.Query), requestedList)
	}
	if err := s.populateDeleteability(ctx, list.Items); err != nil {
		return services.PaginatedList[Account]{}, err
	}

	return list, nil
}

func filterAccountsByQuery(items []Account, query string) []Account {
	matchedGroups := map[string]bool{}
	for _, item := range items {
		if item.TombstonedAt != nil {
			continue
		}
		for index, value := range item.FQN {
			if value != ':' {
				continue
			}
			group := item.FQN[:index]
			if fuzzyrank.Matches(query, fuzzyrank.EntityTerms(services.FQNLeaf(group), group)) {
				matchedGroups[group] = true
			}
		}
	}
	matched := make([]Account, 0, len(items))
	for _, item := range items {
		if fuzzyrank.Matches(query, fuzzyrank.EntityTerms(item.DisplayLabel, item.FQN)) || hasMatchedFQNAncestor(item.FQN, matchedGroups) {
			matched = append(matched, item)
		}
	}
	return matched
}

func hasMatchedFQNAncestor(fqn string, groups map[string]bool) bool {
	for index, value := range fqn {
		if value == ':' && groups[fqn[:index]] {
			return true
		}
	}
	return false
}

// ListBalances returns server-computed balances for active balance accounts.
func (s *Service) ListBalances(ctx context.Context, opts BalanceListOptions) ([]AccountBalance, error) {
	accountIDs := deduplicateIDs(opts.AccountIDs)
	for _, id := range accountIDs {
		if id <= 0 {
			return nil, services.InvalidRequest("account_ids values must be positive")
		}
	}
	if _, err := s.ValidateActiveReferences(ctx, accountIDs, ReferenceOptions{AllowHidden: true}); err != nil {
		if errors.Is(err, services.ErrInvalidReference) {
			return nil, services.InvalidRequest("account_ids reference missing or inactive account")
		}
		return nil, err
	}

	return s.repo.ListBalances(ctx, BalanceListOptions{
		IncludeHidden: opts.IncludeHidden,
		AccountIDs:    accountIDs,
	})
}

// GroupStates derives implicit account groups from active leaves.
func (s *Service) GroupStates(ctx context.Context, includeHidden bool) ([]services.FQNGroupState, error) {
	states, err := s.cache.Snapshot(ctx)
	if err != nil {
		return nil, err
	}

	leaves := make([]services.FQNLeafState, 0, len(states))
	for _, state := range states {
		if !state.active {
			continue
		}
		leaves = append(leaves, services.FQNLeafState{
			FQN:      state.reference.FQN,
			IsHidden: state.reference.IsHidden,
		})
	}

	return services.DeriveFQNGroupStates(leaves, includeHidden), nil
}

// UpdateMutable validates and updates account mutable fields.
func (s *Service) UpdateMutable(ctx context.Context, id int64, input UpdateInput) (Account, error) {
	if id <= 0 {
		return Account{}, services.InvalidRequest("account_id must be positive")
	}
	if !input.hasChanges() {
		return Account{}, services.InvalidRequest("at least one account field is required")
	}
	if input.AccountType != nil && !ValidAccountType(*input.AccountType) {
		return Account{}, services.InvalidRequest("account_type must be one of owned, party, flow, or system")
	}
	if input.Currency.Specified {
		if err := validateCurrency(input.Currency.Value); err != nil {
			return Account{}, err
		}
	}
	if input.DisplayLabel.Specified {
		if err := services.ValidateDisplayLabel(input.DisplayLabel.Value); err != nil {
			return Account{}, err
		}
	}

	var account Account
	if err := s.refs.WithExclusiveLease(ctx, func(ctx context.Context) error {
		current, err := s.repo.Get(ctx, id, false)
		if errors.Is(err, services.ErrNotFound) {
			return services.NotFound("account not found")
		}
		if err != nil {
			return err
		}
		if current.AccountType == AccountTypeSystem {
			return services.InvalidRequest("system accounts are read-only")
		}
		if input.ExternalID.Specified ||
			input.ExternalSystem.Specified ||
			input.AccountType != nil ||
			input.Currency.Specified {
			externalID := current.ExternalID
			if input.ExternalID.Specified {
				externalID = input.ExternalID.Value
			}
			externalSystem := current.ExternalSystem
			if input.ExternalSystem.Specified {
				externalSystem = input.ExternalSystem.Value
			}
			if err := validateExternalIdentifiers(externalID, externalSystem); err != nil {
				return err
			}
			if input.AccountType != nil {
				if *input.AccountType == current.AccountType {
					input.AccountType = nil
				} else if s.typeChangeValidator == nil {
					return services.Conflict("account type change would invalidate existing transaction records")
				} else if err := s.typeChangeValidator.ValidateAccountTypeChange(ctx, id, *input.AccountType); err != nil {
					var validationErr *services.Error
					if errors.As(err, &validationErr) {
						return services.Conflict("account type change would invalidate existing transaction records")
					}
					return err
				}
			}
			if input.Currency.Specified {
				switch {
				case equalNullableStrings(input.Currency.Value, current.Currency):
					input.Currency = OptionalStringUpdate{}
				default:
					usageByID, err := s.repo.ActiveUsage(ctx, []int64{id})
					if err != nil {
						return err
					}
					if usageByID[id].CreditLimitHistory {
						return services.Conflict("account currency cannot change while active credit limit history exists")
					}
					if input.Currency.Value != nil {
						conflicts, err := s.repo.HasActiveRecordCurrencyConflict(ctx, id, *input.Currency.Value)
						if err != nil {
							return err
						}
						if conflicts {
							return services.Conflict("account currency change conflicts with existing journal or recurring-definition records")
						}
					}
				}
			}
			if !input.hasChanges() {
				account = current
				return nil
			}
		}

		updated, err := s.repo.UpdateMutable(ctx, id, input)
		if errors.Is(err, services.ErrNotFound) {
			return services.NotFound("account not found")
		}
		if errors.Is(err, services.ErrConflict) {
			return services.Conflict("account external identifiers changed; retry with both external_id and external_system")
		}
		if err != nil {
			return err
		}

		s.cacheActiveReference(updated)
		account = updated
		return nil
	}); err != nil {
		return Account{}, err
	}

	return withEffectiveDisplayLabel(account), nil
}

// Restructure atomically rewrites an active account FQN subtree from one path to another.
func (s *Service) Restructure(ctx context.Context, from string, to string) (int64, error) {
	if err := services.ValidateFQN(from); err != nil {
		return 0, err
	}
	if err := services.ValidateFQN(to); err != nil {
		return 0, err
	}
	if from == to {
		return 0, services.InvalidRequest("to_fqn must differ from from_fqn")
	}
	if services.FQNAtOrUnder(from, "system") || services.FQNAtOrUnder(to, "system") {
		return 0, services.InvalidRequest("system account paths are read-only")
	}

	var movedCount int64
	if err := s.refs.WithExclusiveLease(ctx, func(ctx context.Context) error {
		states, err := s.cache.Snapshot(ctx)
		if err != nil {
			return err
		}

		moved := map[int64]accountReferenceState{}
		for id, state := range states {
			if state.active && services.FQNAtOrUnder(state.reference.FQN, from) {
				moved[id] = state
			}
		}
		if len(moved) == 0 {
			return services.NotFound("account path not found")
		}

		if services.FQNAtOrUnder(to, from) && !singleLeafMove(moved, from) {
			return services.InvalidRequest("account group cannot be moved into its own subtree")
		}

		for id, state := range states {
			if !state.active {
				continue
			}
			if _, ok := moved[id]; ok {
				continue
			}
			if services.FQNPathConflict(to, state.reference.FQN) {
				return services.Conflict("account destination fqn conflicts with existing account hierarchy")
			}
		}

		count, err := s.repo.RestructureFQNs(ctx, from, to)
		if errors.Is(err, services.ErrConflict) {
			return services.Conflict("account destination fqn conflicts with existing account hierarchy")
		}
		if err != nil {
			return err
		}

		movedCount = count
		s.InvalidateReferenceCache()
		return nil
	}); err != nil {
		return 0, err
	}

	return movedCount, nil
}

// SetHiddenByPath sets hidden state on every active account leaf at or under path.
func (s *Service) SetHiddenByPath(ctx context.Context, path string, hidden bool) (int64, error) {
	if err := services.ValidateFQN(path); err != nil {
		return 0, err
	}
	if services.FQNAtOrUnder(path, "system") {
		return 0, services.InvalidRequest("system account paths are read-only")
	}

	var updatedCount int64
	if err := s.refs.WithExclusiveLease(ctx, func(ctx context.Context) error {
		states, err := s.cache.Snapshot(ctx)
		if err != nil {
			return err
		}

		targetCount := int64(0)
		for _, state := range states {
			if state.active && services.FQNAtOrUnder(state.reference.FQN, path) {
				targetCount++
			}
		}
		if targetCount == 0 {
			return services.NotFound("account path not found")
		}

		if err := s.repo.SetHiddenByPath(ctx, path, hidden); err != nil {
			return err
		}

		updatedCount = targetCount
		s.InvalidateReferenceCache()
		return nil
	}); err != nil {
		return 0, err
	}

	return updatedCount, nil
}

func singleLeafMove(moved map[int64]accountReferenceState, from string) bool {
	if len(moved) != 1 {
		return false
	}
	for _, state := range moved {
		return state.reference.FQN == from
	}
	return false
}

func (input UpdateInput) hasChanges() bool {
	return input.AccountType != nil ||
		input.DisplayLabel.Specified ||
		input.Currency.Specified ||
		input.IsHidden != nil ||
		input.IsFeatured != nil ||
		input.ExternalID.Specified ||
		input.ExternalSystem.Specified
}

func equalNullableStrings(left *string, right *string) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}

	return *left == *right
}

// Delete tombstones an account.
func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return services.InvalidRequest("account_id must be positive")
	}

	if err := s.refs.WithExclusiveLease(ctx, func(ctx context.Context) error {
		current, err := s.repo.Get(ctx, id, false)
		if errors.Is(err, services.ErrNotFound) {
			return services.NotFound("account not found")
		} else if err != nil {
			return err
		}
		if current.AccountType == AccountTypeSystem {
			return services.InvalidRequest("system accounts are read-only")
		}
		usageByID, err := s.repo.ActiveUsage(ctx, []int64{id})
		if err != nil {
			return err
		}
		if usageByID[id].HasActiveDependents() {
			return services.Conflict("account is referenced by active resources")
		}
		if err := s.repo.Tombstone(ctx, id); errors.Is(err, services.ErrNotFound) {
			return services.NotFound("account not found")
		} else if err != nil {
			return err
		}

		s.cacheInactiveReference(id)
		return nil
	}); err != nil {
		return err
	}

	return nil
}

func (s *Service) populateDeleteability(ctx context.Context, accountItems []Account) error {
	activeIDs := make([]int64, 0, len(accountItems))
	for _, account := range accountItems {
		if account.TombstonedAt == nil {
			activeIDs = append(activeIDs, account.ID)
		}
	}
	usageByID, err := s.repo.ActiveUsage(ctx, activeIDs)
	if err != nil {
		return err
	}
	for index := range accountItems {
		usage := usageByID[accountItems[index].ID]
		deletable := accountItems[index].TombstonedAt == nil &&
			accountItems[index].AccountType != AccountTypeSystem &&
			!usage.HasActiveDependents()
		accountItems[index].Deletable = &deletable
		hasCreditLimitHistory := usage.CreditLimitHistory
		accountItems[index].HasCreditLimitHistory = &hasCreditLimitHistory
	}

	return nil
}

type accountReferenceState struct {
	reference Reference
	active    bool
}

func (s *Service) ensureFQNAvailable(ctx context.Context, fqn string) error {
	states, err := s.cache.Snapshot(ctx)
	if err != nil {
		return err
	}
	availability := accountFQNAvailability(fqn, states)
	if availability.availability.Available {
		return nil
	}
	if availability.availability.Reason != nil && *availability.availability.Reason == services.CreationUnavailableReservedNamespace {
		return services.InvalidRequest("system accounts are installed and managed by Mina")
	}
	if availability.conflictingFQN == fqn {
		return services.Conflict("active account fqn already exists")
	}
	if availability.conflictingFQN != "" {
		return services.Conflict("active account fqn conflicts with existing account hierarchy")
	}
	return services.InvalidRequest("invalid account fqn")
}

func (s *Service) loadReferenceCache(ctx context.Context) (map[int64]accountReferenceState, error) {
	accounts, err := s.repo.List(ctx, ListOptions{IncludeHidden: true, IncludeTombstoned: true})
	if err != nil {
		return nil, err
	}

	entries := make(map[int64]accountReferenceState, len(accounts.Items))
	for _, account := range accounts.Items {
		entries[account.ID] = accountReferenceStateFromAccount(account)
	}

	return entries, nil
}

func (s *Service) cacheActiveReference(account Account) {
	s.cache.Put(account.ID, accountReferenceStateFromAccount(account))
}

func accountReferenceStateFromAccount(account Account) accountReferenceState {
	return accountReferenceState{
		reference: Reference{
			ID:                   account.ID,
			FQN:                  account.FQN,
			DisplayLabelOverride: account.DisplayLabelOverride,
			AccountType:          account.AccountType,
			IsHidden:             account.IsHidden,
			Currency:             account.Currency,
			ExternalID:           account.ExternalID,
		},
		active: account.TombstonedAt == nil,
	}
}

func (s *Service) cacheInactiveReference(id int64) {
	s.cache.Modify(id, func(state accountReferenceState, ok bool) accountReferenceState {
		if !ok {
			state.reference.ID = id
		}
		state.active = false
		return state
	})
}

func deduplicateIDs(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	uniqueIDs := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return []int64{id}
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		uniqueIDs = append(uniqueIDs, id)
	}

	return uniqueIDs
}

func validateCurrency(currency *string) error {
	if currency == nil {
		return nil
	}
	if !values.ValidCurrencyCode(*currency) {
		return services.InvalidRequest("currency must be an ISO 4217 code or crypto code prefixed with C::")
	}

	return nil
}

func withEffectiveDisplayLabel(account Account) Account {
	account.DisplayLabel = services.EffectiveDisplayLabel(account.FQN, account.DisplayLabelOverride)
	return account
}

func validateExternalIdentifiers(externalID *string, externalSystem *string) error {
	if externalID == nil && externalSystem == nil {
		return nil
	}
	if externalID == nil || externalSystem == nil {
		return services.InvalidRequest("external_id and external_system must be provided together")
	}
	if strings.TrimSpace(*externalID) != *externalID || *externalID == "" {
		return services.InvalidRequest("external_id must be non-empty without leading or trailing whitespace")
	}
	if strings.TrimSpace(*externalSystem) != *externalSystem || *externalSystem == "" {
		return services.InvalidRequest("external_system must be non-empty without leading or trailing whitespace")
	}

	return nil
}
