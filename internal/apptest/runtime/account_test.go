package runtime_test

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/mishamsk/mina/internal/apptest"
	"github.com/mishamsk/mina/internal/httpclient"
	"github.com/oapi-codegen/nullable"
)

func TestAccountCreateReadListUpdateDeleteBoundary(t *testing.T) {
	client := newSharedClient(t)

	currency := "USD"
	externalID := "acct-123"
	externalSystem := "plaid"
	created, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:            "checking:Chase:Primary",
		AccountType:    httpclient.WritableAccountTypeOwned,
		Currency:       &currency,
		ExternalId:     &externalID,
		ExternalSystem: &externalSystem,
	})
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	if created.StatusCode() != http.StatusCreated {
		t.Fatalf("create status = %d, want %d; body %s", created.StatusCode(), http.StatusCreated, created.Body)
	}
	assertAccountHierarchy(t, *created.JSON201, httpclient.AccountTypeOwned, "checking:Chase", "Primary", 2)
	if created.JSON201.Currency == nil || *created.JSON201.Currency != "USD" {
		t.Fatalf("currency = %v, want USD", created.JSON201.Currency)
	}
	if created.JSON201.IsFeatured {
		t.Fatal("created account featured = true, want false")
	}

	read, err := client.REST().GetAccountWithResponse(context.Background(), created.JSON201.AccountId, nil)
	if err != nil {
		t.Fatalf("read request: %v", err)
	}
	if read.StatusCode() != http.StatusOK {
		t.Fatalf("read status = %d, want %d; body %s", read.StatusCode(), http.StatusOK, read.Body)
	}
	if read.JSON200.AccountId != created.JSON201.AccountId {
		t.Fatalf("read account id = %d, want %d", read.JSON200.AccountId, created.JSON201.AccountId)
	}
	if read.JSON200.AccountType != httpclient.AccountTypeOwned {
		t.Fatalf("read account_type = %q, want %q", read.JSON200.AccountType, httpclient.AccountTypeOwned)
	}

	hiddenValue := true
	featuredValue := true
	hidden, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "credit:Amex:Blue",
		AccountType: httpclient.WritableAccountTypeOwned,
		IsHidden:    &hiddenValue,
		IsFeatured:  &featuredValue,
		Currency:    &currency,
	})
	if err != nil {
		t.Fatalf("hidden create request: %v", err)
	}
	if hidden.StatusCode() != http.StatusCreated {
		t.Fatalf("hidden create status = %d, want %d; body %s", hidden.StatusCode(), http.StatusCreated, hidden.Body)
	}
	accountTypeOwned := httpclient.AccountTypeOwned

	defaultList, err := client.REST().ListAccountsWithResponse(context.Background(), &httpclient.ListAccountsParams{AccountType: accountTypes(accountTypeOwned)})
	if err != nil {
		t.Fatalf("default list request: %v", err)
	}
	if defaultList.StatusCode() != http.StatusOK {
		t.Fatalf("default list status = %d, want %d; body %s", defaultList.StatusCode(), http.StatusOK, defaultList.Body)
	}
	assertAccountIDs(t, defaultList.JSON200.Accounts, []int64{created.JSON201.AccountId})
	assertAccountTypes(t, defaultList.JSON200.Accounts, []httpclient.AccountType{httpclient.AccountTypeOwned})
	if defaultList.JSON200.TotalCount != 1 {
		t.Fatalf("default account total_count = %d, want 1", defaultList.JSON200.TotalCount)
	}

	includeHidden, err := client.REST().ListAccountsWithResponse(context.Background(), &httpclient.ListAccountsParams{
		IncludeHidden: &hiddenValue,
		AccountType:   accountTypes(accountTypeOwned),
	})
	if err != nil {
		t.Fatalf("include hidden request: %v", err)
	}
	if includeHidden.StatusCode() != http.StatusOK {
		t.Fatalf("include hidden status = %d, want %d; body %s", includeHidden.StatusCode(), http.StatusOK, includeHidden.Body)
	}
	assertAccountIDs(t, includeHidden.JSON200.Accounts, []int64{created.JSON201.AccountId, hidden.JSON201.AccountId})
	assertAccountTypes(t, includeHidden.JSON200.Accounts, []httpclient.AccountType{httpclient.AccountTypeOwned, httpclient.AccountTypeOwned})
	assertAccountFeatured(t, includeHidden.JSON200.Accounts, []bool{false, true})
	if includeHidden.JSON200.TotalCount != 2 {
		t.Fatalf("include hidden account total_count = %d, want 2", includeHidden.JSON200.TotalCount)
	}

	systemAccount := fixedSystemAccounts(t, client)["system:opening_balance"]
	if systemAccount.IsHidden {
		t.Fatal("system account hidden = true, want false")
	}

	defaultAfterSystem, err := client.REST().ListAccountsWithResponse(context.Background(), nil)
	if err != nil {
		t.Fatalf("default after system list request: %v", err)
	}
	if defaultAfterSystem.StatusCode() != http.StatusOK {
		t.Fatalf("default after system list status = %d, want %d; body %s", defaultAfterSystem.StatusCode(), http.StatusOK, defaultAfterSystem.Body)
	}
	if defaultAfterSystem.JSON200.TotalCount != 5 {
		t.Fatalf("default account total_count = %d, want 5", defaultAfterSystem.JSON200.TotalCount)
	}

	featuredOnly, err := client.REST().ListAccountsWithResponse(context.Background(), &httpclient.ListAccountsParams{
		IncludeHidden: &hiddenValue,
		IsFeatured:    &featuredValue,
	})
	if err != nil {
		t.Fatalf("featured list request: %v", err)
	}
	if featuredOnly.StatusCode() != http.StatusOK {
		t.Fatalf("featured list status = %d, want %d; body %s", featuredOnly.StatusCode(), http.StatusOK, featuredOnly.Body)
	}
	assertAccountIDs(t, featuredOnly.JSON200.Accounts, []int64{hidden.JSON201.AccountId})

	defaultFeaturedOnly, err := client.REST().ListAccountsWithResponse(context.Background(), &httpclient.ListAccountsParams{
		IsFeatured: &featuredValue,
	})
	if err != nil {
		t.Fatalf("default featured list request: %v", err)
	}
	if defaultFeaturedOnly.StatusCode() != http.StatusOK {
		t.Fatalf("default featured list status = %d, want %d; body %s", defaultFeaturedOnly.StatusCode(), http.StatusOK, defaultFeaturedOnly.Body)
	}
	assertAccountIDs(t, defaultFeaturedOnly.JSON200.Accounts, nil)

	unfeaturedValue := false
	unfeatured, err := client.REST().ListAccountsWithResponse(context.Background(), &httpclient.ListAccountsParams{
		IncludeHidden: &hiddenValue,
		IsFeatured:    &unfeaturedValue,
	})
	if err != nil {
		t.Fatalf("unfeatured list request: %v", err)
	}
	if unfeatured.StatusCode() != http.StatusOK {
		t.Fatalf("unfeatured list status = %d, want %d; body %s", unfeatured.StatusCode(), http.StatusOK, unfeatured.Body)
	}
	if unfeatured.JSON200.TotalCount != 5 {
		t.Fatalf("unfeatured account total_count = %d, want 5", unfeatured.JSON200.TotalCount)
	}

	balanceAccounts, err := client.REST().ListAccountsWithResponse(context.Background(), &httpclient.ListAccountsParams{AccountType: accountTypes(accountTypeOwned)})
	if err != nil {
		t.Fatalf("balance account type list request: %v", err)
	}
	if balanceAccounts.StatusCode() != http.StatusOK {
		t.Fatalf("balance account type list status = %d, want %d; body %s", balanceAccounts.StatusCode(), http.StatusOK, balanceAccounts.Body)
	}
	assertAccountIDs(t, balanceAccounts.JSON200.Accounts, []int64{created.JSON201.AccountId})
	if balanceAccounts.JSON200.TotalCount != 1 {
		t.Fatalf("balance account total_count = %d, want 1", balanceAccounts.JSON200.TotalCount)
	}

	accountTypeSystem := httpclient.AccountTypeSystem
	systemAccounts, err := client.REST().ListAccountsWithResponse(context.Background(), &httpclient.ListAccountsParams{AccountType: accountTypes(accountTypeSystem)})
	if err != nil {
		t.Fatalf("system account type list request: %v", err)
	}
	if systemAccounts.StatusCode() != http.StatusOK {
		t.Fatalf("system account type list status = %d, want %d; body %s", systemAccounts.StatusCode(), http.StatusOK, systemAccounts.Body)
	}
	if systemAccounts.JSON200.TotalCount != 4 {
		t.Fatalf("system account total_count = %d, want 4", systemAccounts.JSON200.TotalCount)
	}

	accountTypeFlow := httpclient.AccountTypeFlow
	flowAccounts, err := client.REST().ListAccountsWithResponse(context.Background(), &httpclient.ListAccountsParams{AccountType: accountTypes(accountTypeFlow)})
	if err != nil {
		t.Fatalf("flow account type list request: %v", err)
	}
	if flowAccounts.StatusCode() != http.StatusOK {
		t.Fatalf("flow account type list status = %d, want %d; body %s", flowAccounts.StatusCode(), http.StatusOK, flowAccounts.Body)
	}
	assertAccountIDs(t, flowAccounts.JSON200.Accounts, nil)
	if flowAccounts.JSON200.TotalCount != 0 {
		t.Fatalf("flow account total_count = %d, want 0", flowAccounts.JSON200.TotalCount)
	}

	hideSystem, err := client.REST().UpdateAccountWithResponse(context.Background(), systemAccount.AccountId, httpclient.UpdateAccountRequest{
		IsHidden: &hiddenValue,
	})
	if err != nil {
		t.Fatalf("hide system update request: %v", err)
	}
	if hideSystem.StatusCode() != http.StatusBadRequest {
		t.Fatalf("hide system update status = %d, want %d; body %s", hideSystem.StatusCode(), http.StatusBadRequest, hideSystem.Body)
	}
	defaultAfterHideSystem, err := client.REST().ListAccountsWithResponse(context.Background(), nil)
	if err != nil {
		t.Fatalf("default after hide system list request: %v", err)
	}
	if defaultAfterHideSystem.StatusCode() != http.StatusOK {
		t.Fatalf("default after hide system list status = %d, want %d; body %s", defaultAfterHideSystem.StatusCode(), http.StatusOK, defaultAfterHideSystem.Body)
	}
	if defaultAfterHideSystem.JSON200.TotalCount != 5 {
		t.Fatalf("default account total_count after rejected system mutation = %d, want 5", defaultAfterHideSystem.JSON200.TotalCount)
	}

	featureCreated, err := client.REST().UpdateAccountWithResponse(context.Background(), created.JSON201.AccountId, httpclient.UpdateAccountRequest{
		IsFeatured: &featuredValue,
	})
	if err != nil {
		t.Fatalf("feature update request: %v", err)
	}
	if featureCreated.StatusCode() != http.StatusOK {
		t.Fatalf("feature update status = %d, want %d; body %s", featureCreated.StatusCode(), http.StatusOK, featureCreated.Body)
	}
	if !featureCreated.JSON200.IsFeatured {
		t.Fatal("featured account featured = false, want true")
	}
	if featureCreated.JSON200.IsHidden {
		t.Fatal("featured account hidden = true, want omitted is_hidden to preserve false")
	}
	if featureCreated.JSON200.ExternalId == nil || *featureCreated.JSON200.ExternalId != "acct-123" {
		t.Fatalf("feature update external_id = %v, want acct-123", featureCreated.JSON200.ExternalId)
	}
	if featureCreated.JSON200.ExternalSystem == nil || *featureCreated.JSON200.ExternalSystem != "plaid" {
		t.Fatalf("feature update external_system = %v, want plaid", featureCreated.JSON200.ExternalSystem)
	}

	unfeaturedUpdate, err := client.REST().UpdateAccountWithResponse(context.Background(), created.JSON201.AccountId, httpclient.UpdateAccountRequest{
		IsFeatured: &unfeaturedValue,
	})
	if err != nil {
		t.Fatalf("unfeature update request: %v", err)
	}
	if unfeaturedUpdate.StatusCode() != http.StatusOK {
		t.Fatalf("unfeature update status = %d, want %d; body %s", unfeaturedUpdate.StatusCode(), http.StatusOK, unfeaturedUpdate.Body)
	}
	if unfeaturedUpdate.JSON200.IsFeatured {
		t.Fatal("unfeatured account featured = true, want false")
	}

	refeaturedUpdate, err := client.REST().UpdateAccountWithResponse(context.Background(), created.JSON201.AccountId, httpclient.UpdateAccountRequest{
		IsFeatured: &featuredValue,
	})
	if err != nil {
		t.Fatalf("refeature update request: %v", err)
	}
	if refeaturedUpdate.StatusCode() != http.StatusOK {
		t.Fatalf("refeature update status = %d, want %d; body %s", refeaturedUpdate.StatusCode(), http.StatusOK, refeaturedUpdate.Body)
	}
	if !refeaturedUpdate.JSON200.IsFeatured {
		t.Fatal("refeatured account featured = false, want true")
	}

	updatedExternalID := "acct-456"
	updatedExternalSystem := "manual"
	updated, err := client.REST().UpdateAccountWithResponse(context.Background(), created.JSON201.AccountId, httpclient.UpdateAccountRequest{
		IsHidden:       &hiddenValue,
		ExternalId:     nullable.NewNullableWithValue(updatedExternalID),
		ExternalSystem: nullable.NewNullableWithValue(updatedExternalSystem),
	})
	if err != nil {
		t.Fatalf("update request: %v", err)
	}
	if updated.StatusCode() != http.StatusOK {
		t.Fatalf("update status = %d, want %d; body %s", updated.StatusCode(), http.StatusOK, updated.Body)
	}
	if !updated.JSON200.IsHidden {
		t.Fatal("updated account hidden = false, want true")
	}
	if updated.JSON200.AccountType != httpclient.AccountTypeOwned {
		t.Fatalf("type-omitted update account_type = %q, want %q", updated.JSON200.AccountType, httpclient.AccountTypeOwned)
	}
	if !updated.JSON200.IsFeatured {
		t.Fatal("updated account featured = false, want true")
	}
	if updated.JSON200.ExternalId == nil || *updated.JSON200.ExternalId != "acct-456" {
		t.Fatalf("external_id = %v, want acct-456", updated.JSON200.ExternalId)
	}
	if updated.JSON200.ExternalSystem == nil || *updated.JSON200.ExternalSystem != "manual" {
		t.Fatalf("external_system = %v, want manual", updated.JSON200.ExternalSystem)
	}

	updatedExternalIDOnly := "acct-789"
	updatedIDOnly, err := client.REST().UpdateAccountWithResponse(context.Background(), created.JSON201.AccountId, httpclient.UpdateAccountRequest{
		ExternalId: nullable.NewNullableWithValue(updatedExternalIDOnly),
	})
	if err != nil {
		t.Fatalf("external_id-only update request: %v", err)
	}
	if updatedIDOnly.StatusCode() != http.StatusOK {
		t.Fatalf("external_id-only update status = %d, want %d; body %s", updatedIDOnly.StatusCode(), http.StatusOK, updatedIDOnly.Body)
	}
	if updatedIDOnly.JSON200.ExternalId == nil || *updatedIDOnly.JSON200.ExternalId != "acct-789" {
		t.Fatalf("external_id-only external_id = %v, want acct-789", updatedIDOnly.JSON200.ExternalId)
	}
	if updatedIDOnly.JSON200.ExternalSystem == nil || *updatedIDOnly.JSON200.ExternalSystem != "manual" {
		t.Fatalf("external_id-only external_system = %v, want manual", updatedIDOnly.JSON200.ExternalSystem)
	}

	updatedExternalSystemOnly := "manual-v2"
	updatedSystemOnly, err := client.REST().UpdateAccountWithResponse(context.Background(), created.JSON201.AccountId, httpclient.UpdateAccountRequest{
		ExternalSystem: nullable.NewNullableWithValue(updatedExternalSystemOnly),
	})
	if err != nil {
		t.Fatalf("external_system-only update request: %v", err)
	}
	if updatedSystemOnly.StatusCode() != http.StatusOK {
		t.Fatalf("external_system-only update status = %d, want %d; body %s", updatedSystemOnly.StatusCode(), http.StatusOK, updatedSystemOnly.Body)
	}
	if updatedSystemOnly.JSON200.ExternalId == nil || *updatedSystemOnly.JSON200.ExternalId != "acct-789" {
		t.Fatalf("external_system-only external_id = %v, want acct-789", updatedSystemOnly.JSON200.ExternalId)
	}
	if updatedSystemOnly.JSON200.ExternalSystem == nil || *updatedSystemOnly.JSON200.ExternalSystem != "manual-v2" {
		t.Fatalf("external_system-only external_system = %v, want manual-v2", updatedSystemOnly.JSON200.ExternalSystem)
	}

	clearedExternal, err := client.REST().UpdateAccountWithResponse(context.Background(), created.JSON201.AccountId, httpclient.UpdateAccountRequest{
		ExternalId:     nullable.NewNullNullable[string](),
		ExternalSystem: nullable.NewNullNullable[string](),
	})
	if err != nil {
		t.Fatalf("clear external identifiers request: %v", err)
	}
	if clearedExternal.StatusCode() != http.StatusOK {
		t.Fatalf("clear external identifiers status = %d, want %d; body %s", clearedExternal.StatusCode(), http.StatusOK, clearedExternal.Body)
	}
	if clearedExternal.JSON200.ExternalId != nil {
		t.Fatalf("cleared external_id = %v, want nil", clearedExternal.JSON200.ExternalId)
	}
	if clearedExternal.JSON200.ExternalSystem != nil {
		t.Fatalf("cleared external_system = %v, want nil", clearedExternal.JSON200.ExternalSystem)
	}

	afterHide, err := client.REST().ListAccountsWithResponse(context.Background(), &httpclient.ListAccountsParams{AccountType: accountTypes(accountTypeOwned)})
	if err != nil {
		t.Fatalf("after hide list request: %v", err)
	}
	if afterHide.StatusCode() != http.StatusOK {
		t.Fatalf("after hide list status = %d, want %d; body %s", afterHide.StatusCode(), http.StatusOK, afterHide.Body)
	}
	assertAccountIDs(t, afterHide.JSON200.Accounts, nil)

	visibleDeleted, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "savings:Ally:Reserve",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &currency,
	})
	if err != nil {
		t.Fatalf("visible delete create request: %v", err)
	}
	if visibleDeleted.StatusCode() != http.StatusCreated {
		t.Fatalf("visible delete create status = %d, want %d; body %s", visibleDeleted.StatusCode(), http.StatusCreated, visibleDeleted.Body)
	}
	visibleDelete, err := client.REST().DeleteAccountWithResponse(context.Background(), visibleDeleted.JSON201.AccountId)
	if err != nil {
		t.Fatalf("visible delete request: %v", err)
	}
	if visibleDelete.StatusCode() != http.StatusNoContent {
		t.Fatalf("visible delete status = %d, want %d; body %s", visibleDelete.StatusCode(), http.StatusNoContent, visibleDelete.Body)
	}
	defaultAfterVisibleDelete, err := client.REST().ListAccountsWithResponse(context.Background(), &httpclient.ListAccountsParams{AccountType: accountTypes(accountTypeOwned)})
	if err != nil {
		t.Fatalf("default after visible delete request: %v", err)
	}
	if defaultAfterVisibleDelete.StatusCode() != http.StatusOK {
		t.Fatalf("default after visible delete status = %d, want %d; body %s", defaultAfterVisibleDelete.StatusCode(), http.StatusOK, defaultAfterVisibleDelete.Body)
	}
	assertAccountIDs(t, defaultAfterVisibleDelete.JSON200.Accounts, nil)

	deleted, err := client.REST().DeleteAccountWithResponse(context.Background(), hidden.JSON201.AccountId)
	if err != nil {
		t.Fatalf("delete request: %v", err)
	}
	if deleted.StatusCode() != http.StatusNoContent {
		t.Fatalf("delete status = %d, want %d; body %s", deleted.StatusCode(), http.StatusNoContent, deleted.Body)
	}

	missing, err := client.REST().GetAccountWithResponse(context.Background(), hidden.JSON201.AccountId, nil)
	if err != nil {
		t.Fatalf("get deleted request: %v", err)
	}
	if missing.StatusCode() != http.StatusNotFound {
		t.Fatalf("get deleted status = %d, want %d; body %s", missing.StatusCode(), http.StatusNotFound, missing.Body)
	}

	includeTombstoned := true
	deletedRead, err := client.REST().GetAccountWithResponse(context.Background(), hidden.JSON201.AccountId, &httpclient.GetAccountParams{IncludeTombstoned: &includeTombstoned})
	if err != nil {
		t.Fatalf("get deleted with tombstones request: %v", err)
	}
	if deletedRead.StatusCode() != http.StatusOK {
		t.Fatalf("get deleted with tombstones status = %d, want %d; body %s", deletedRead.StatusCode(), http.StatusOK, deletedRead.Body)
	}
	if deletedRead.JSON200.TombstonedAt == nil {
		t.Fatal("get deleted with tombstones tombstoned_at = nil, want timestamp")
	}
	if deletedRead.JSON200.AccountType != httpclient.AccountTypeOwned {
		t.Fatalf("get deleted with tombstones account_type = %q, want %q", deletedRead.JSON200.AccountType, httpclient.AccountTypeOwned)
	}

	withTombstones, err := client.REST().ListAccountsWithResponse(context.Background(), &httpclient.ListAccountsParams{
		IncludeHidden:     &hiddenValue,
		IncludeTombstoned: &includeTombstoned,
		AccountType:       accountTypes(accountTypeOwned),
	})
	if err != nil {
		t.Fatalf("include tombstones request: %v", err)
	}
	if withTombstones.StatusCode() != http.StatusOK {
		t.Fatalf("include tombstones status = %d, want %d; body %s", withTombstones.StatusCode(), http.StatusOK, withTombstones.Body)
	}
	assertAccountIDs(t, withTombstones.JSON200.Accounts, []int64{created.JSON201.AccountId, hidden.JSON201.AccountId, visibleDeleted.JSON201.AccountId})
	assertAccountTypes(t, withTombstones.JSON200.Accounts, []httpclient.AccountType{httpclient.AccountTypeOwned, httpclient.AccountTypeOwned, httpclient.AccountTypeOwned})
	assertAccountFeatured(t, withTombstones.JSON200.Accounts, []bool{true, true, false})
}

func TestAccountDisplayLabelsBoundary(t *testing.T) {
	client := newSharedClient(t)
	ctx := context.Background()

	oneSegment, err := client.REST().CreateAccountWithResponse(ctx, httpclient.CreateAccountRequest{
		Fqn:         "Wallet",
		AccountType: httpclient.WritableAccountTypeOwned,
	})
	requireClientResponse(t, "create one-segment display-label fallback", err, oneSegment.StatusCode(), http.StatusCreated, oneSegment.Body)
	if oneSegment.JSON201.DisplayLabel != "Wallet" {
		t.Fatalf("one-segment display_label = %q, want Wallet", oneSegment.JSON201.DisplayLabel)
	}
	if oneSegment.JSON201.DisplayLabelOverride != nil {
		t.Fatalf("one-segment display_label_override = %q, want null", *oneSegment.JSON201.DisplayLabelOverride)
	}

	multiSegment, err := client.REST().CreateAccountWithResponse(ctx, httpclient.CreateAccountRequest{
		Fqn:         "banks:Chase:checking:Joint",
		AccountType: httpclient.WritableAccountTypeOwned,
	})
	requireClientResponse(t, "create multi-segment display-label fallback", err, multiSegment.StatusCode(), http.StatusCreated, multiSegment.Body)
	if multiSegment.JSON201.DisplayLabel != "checking:Joint" {
		t.Fatalf("multi-segment display_label = %q, want checking:Joint", multiSegment.JSON201.DisplayLabel)
	}
	if multiSegment.JSON201.DisplayLabelOverride != nil {
		t.Fatalf("multi-segment display_label_override = %q, want null", *multiSegment.JSON201.DisplayLabelOverride)
	}

	explicitLabel := "Amazon"
	explicit, err := client.REST().CreateAccountWithResponse(ctx, httpclient.CreateAccountRequest{
		Fqn:          "merchant:Amazon:flow",
		DisplayLabel: &explicitLabel,
		AccountType:  httpclient.WritableAccountTypeFlow,
	})
	requireClientResponse(t, "create explicit display label", err, explicit.StatusCode(), http.StatusCreated, explicit.Body)
	if explicit.JSON201.DisplayLabel != explicitLabel {
		t.Fatalf("explicit display_label = %q, want %q", explicit.JSON201.DisplayLabel, explicitLabel)
	}
	if explicit.JSON201.DisplayLabelOverride == nil || *explicit.JSON201.DisplayLabelOverride != explicitLabel {
		t.Fatalf("explicit display_label_override = %v, want %q", explicit.JSON201.DisplayLabelOverride, explicitLabel)
	}
	if explicit.JSON201.Name != "flow" {
		t.Fatalf("explicit name = %q, want flow", explicit.JSON201.Name)
	}

	read, err := client.REST().GetAccountWithResponse(ctx, explicit.JSON201.AccountId, nil)
	requireClientResponse(t, "get explicit display label", err, read.StatusCode(), http.StatusOK, read.Body)
	if read.JSON200.DisplayLabel != explicitLabel {
		t.Fatalf("read display_label = %q, want %q", read.JSON200.DisplayLabel, explicitLabel)
	}
	if read.JSON200.DisplayLabelOverride == nil || *read.JSON200.DisplayLabelOverride != explicitLabel {
		t.Fatalf("read display_label_override = %v, want %q", read.JSON200.DisplayLabelOverride, explicitLabel)
	}
	if read.JSON200.Name != "flow" {
		t.Fatalf("read name = %q, want flow", read.JSON200.Name)
	}

	listed, err := client.REST().ListAccountsWithResponse(ctx, nil)
	requireClientResponse(t, "list display labels", err, listed.StatusCode(), http.StatusOK, listed.Body)
	listedFQNs := make([]string, 0, len(listed.JSON200.Accounts))
	labelsByFQN := make(map[string]string, len(listed.JSON200.Accounts))
	overridesByFQN := make(map[string]*string, len(listed.JSON200.Accounts))
	namesByFQN := make(map[string]string, len(listed.JSON200.Accounts))
	for _, account := range listed.JSON200.Accounts {
		listedFQNs = append(listedFQNs, account.Fqn)
		labelsByFQN[account.Fqn] = account.DisplayLabel
		overridesByFQN[account.Fqn] = account.DisplayLabelOverride
		namesByFQN[account.Fqn] = account.Name
	}
	if !slices.IsSorted(listedFQNs) {
		t.Fatalf("listed account FQNs = %q, want FQN order", listedFQNs)
	}
	if labelsByFQN[multiSegment.JSON201.Fqn] != "checking:Joint" || labelsByFQN[explicit.JSON201.Fqn] != explicitLabel {
		t.Fatalf("listed display labels = %+v", labelsByFQN)
	}
	if namesByFQN[explicit.JSON201.Fqn] != "flow" {
		t.Fatalf("listed names = %+v, want %q name flow", namesByFQN, explicit.JSON201.Fqn)
	}
	if overridesByFQN[multiSegment.JSON201.Fqn] != nil || overridesByFQN[explicit.JSON201.Fqn] == nil || *overridesByFQN[explicit.JSON201.Fqn] != explicitLabel {
		t.Fatalf("listed display label overrides = %+v", overridesByFQN)
	}

	hidden := true
	preserved, err := client.REST().UpdateAccountWithResponse(ctx, explicit.JSON201.AccountId, httpclient.UpdateAccountRequest{
		IsHidden: &hidden,
	})
	requireClientResponse(t, "preserve omitted display label", err, preserved.StatusCode(), http.StatusOK, preserved.Body)
	if preserved.JSON200.DisplayLabel != explicitLabel {
		t.Fatalf("preserved display_label = %q, want %q", preserved.JSON200.DisplayLabel, explicitLabel)
	}
	if preserved.JSON200.DisplayLabelOverride == nil || *preserved.JSON200.DisplayLabelOverride != explicitLabel {
		t.Fatalf("preserved display_label_override = %v, want %q", preserved.JSON200.DisplayLabelOverride, explicitLabel)
	}
	if !preserved.JSON200.IsHidden {
		t.Fatal("preserved account is_hidden = false, want true")
	}

	updatedLabel := "Amazon balance"
	updated, err := client.REST().UpdateAccountWithResponse(ctx, explicit.JSON201.AccountId, httpclient.UpdateAccountRequest{
		DisplayLabel: nullable.NewNullableWithValue(updatedLabel),
	})
	requireClientResponse(t, "update display label", err, updated.StatusCode(), http.StatusOK, updated.Body)
	if updated.JSON200.DisplayLabel != updatedLabel {
		t.Fatalf("updated display_label = %q, want %q", updated.JSON200.DisplayLabel, updatedLabel)
	}
	if updated.JSON200.DisplayLabelOverride == nil || *updated.JSON200.DisplayLabelOverride != updatedLabel {
		t.Fatalf("updated display_label_override = %v, want %q", updated.JSON200.DisplayLabelOverride, updatedLabel)
	}

	cleared, err := client.REST().UpdateAccountWithResponse(ctx, explicit.JSON201.AccountId, httpclient.UpdateAccountRequest{
		DisplayLabel: nullable.NewNullNullable[string](),
	})
	requireClientResponse(t, "clear display label", err, cleared.StatusCode(), http.StatusOK, cleared.Body)
	if cleared.JSON200.DisplayLabel != "Amazon:flow" {
		t.Fatalf("cleared display_label = %q, want Amazon:flow", cleared.JSON200.DisplayLabel)
	}
	if cleared.JSON200.DisplayLabelOverride != nil {
		t.Fatalf("cleared display_label_override = %q, want null", *cleared.JSON200.DisplayLabelOverride)
	}

	customAgain, err := client.REST().UpdateAccountWithResponse(ctx, explicit.JSON201.AccountId, httpclient.UpdateAccountRequest{
		DisplayLabel: nullable.NewNullableWithValue(explicitLabel),
	})
	requireClientResponse(t, "restore explicit display label", err, customAgain.StatusCode(), http.StatusOK, customAgain.Body)

	restructure := restructureAccounts(t, client, "merchant:Amazon", "merchant:AmazonStore")
	if restructure.JSON200.MovedCount != 1 {
		t.Fatalf("explicit-label restructure moved_count = %d, want 1", restructure.JSON200.MovedCount)
	}
	assertAccountDisplayLabel(t, client, explicit.JSON201.AccountId, explicitLabel)

	restructure = restructureAccounts(t, client, "banks:Chase:checking", "banks:Chase:spending")
	if restructure.JSON200.MovedCount != 1 {
		t.Fatalf("fallback-label restructure moved_count = %d, want 1", restructure.JSON200.MovedCount)
	}
	assertAccountDisplayLabel(t, client, multiSegment.JSON201.AccountId, "spending:Joint")

	for index, invalid := range []string{"", " leading", "trailing "} {
		invalidCreate, err := client.REST().CreateAccountWithResponse(ctx, httpclient.CreateAccountRequest{
			Fqn:          fmt.Sprintf("invalid:label:%d", index),
			DisplayLabel: &invalid,
			AccountType:  httpclient.WritableAccountTypeFlow,
		})
		requireNoTransportError(t, "reject invalid create display label", err)
		if invalidCreate.StatusCode() != http.StatusBadRequest || invalidCreate.JSON400.Error.Code != httpclient.APIErrorCodeInvalidRequest {
			t.Fatalf("invalid create display label %q response = %d %+v", invalid, invalidCreate.StatusCode(), invalidCreate.JSON400)
		}
	}

	invalidUpdate := " surrounding "
	rejectedUpdate, err := client.REST().UpdateAccountWithResponse(ctx, oneSegment.JSON201.AccountId, httpclient.UpdateAccountRequest{
		DisplayLabel: nullable.NewNullableWithValue(invalidUpdate),
	})
	requireNoTransportError(t, "reject invalid update display label", err)
	if rejectedUpdate.StatusCode() != http.StatusBadRequest || rejectedUpdate.JSON400.Error.Code != httpclient.APIErrorCodeInvalidRequest {
		t.Fatalf("invalid update display label response = %d %+v", rejectedUpdate.StatusCode(), rejectedUpdate.JSON400)
	}
}

func assertAccountDisplayLabel(t *testing.T, client *apptest.Client, accountID int64, want string) {
	t.Helper()
	response, err := client.REST().GetAccountWithResponse(context.Background(), accountID, nil)
	requireClientResponse(t, "get account display label", err, response.StatusCode(), http.StatusOK, response.Body)
	if response.JSON200.DisplayLabel != want {
		t.Fatalf("display_label = %q, want %q", response.JSON200.DisplayLabel, want)
	}
}

func TestAccountTypeChangeBoundary(t *testing.T) {
	client := newSharedClient(t)
	scenario := client.Scenario()
	currency := "USD"

	empty, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "accounts:TypeChange:Empty",
		AccountType: httpclient.WritableAccountTypeFlow,
		Currency:    &currency,
	})
	requireNoTransportError(t, "create empty flow account", err)
	if empty.StatusCode() != http.StatusCreated {
		t.Fatalf("create empty flow account status = %d, want %d; body %s", empty.StatusCode(), http.StatusCreated, empty.Body)
	}
	ownedType := httpclient.WritableAccountTypeOwned
	emptyChanged, err := client.REST().UpdateAccountWithResponse(context.Background(), empty.JSON201.AccountId, httpclient.UpdateAccountRequest{AccountType: &ownedType})
	requireNoTransportError(t, "change empty account type", err)
	if emptyChanged.StatusCode() != http.StatusOK {
		t.Fatalf("change empty account type status = %d, want %d; body %s", emptyChanged.StatusCode(), http.StatusOK, emptyChanged.Body)
	}
	if emptyChanged.JSON200.AccountType != httpclient.AccountTypeOwned {
		t.Fatalf("changed empty account type = %q, want %q", emptyChanged.JSON200.AccountType, httpclient.AccountTypeOwned)
	}

	emptyRead, err := client.REST().GetAccountWithResponse(context.Background(), empty.JSON201.AccountId, nil)
	requireNoTransportError(t, "read changed empty account", err)
	if emptyRead.StatusCode() != http.StatusOK || emptyRead.JSON200.AccountType != httpclient.AccountTypeOwned {
		t.Fatalf("read changed empty account = %+v, want owned; body %s", emptyRead.JSON200, emptyRead.Body)
	}
	accountTypeOwned := httpclient.AccountTypeOwned
	balanceAccounts, err := client.REST().ListAccountsWithResponse(context.Background(), &httpclient.ListAccountsParams{AccountType: accountTypes(accountTypeOwned)})
	requireNoTransportError(t, "list changed balance account", err)
	if balanceAccounts.StatusCode() != http.StatusOK {
		t.Fatalf("list changed balance account status = %d, want %d; body %s", balanceAccounts.StatusCode(), http.StatusOK, balanceAccounts.Body)
	}
	assertAccountIDs(t, balanceAccounts.JSON200.Accounts, []int64{empty.JSON201.AccountId})
	flowType := httpclient.AccountTypeFlow
	flowAccounts, err := client.REST().ListAccountsWithResponse(context.Background(), &httpclient.ListAccountsParams{AccountType: accountTypes(flowType)})
	requireNoTransportError(t, "list changed flow account", err)
	if flowAccounts.StatusCode() != http.StatusOK {
		t.Fatalf("list changed flow account status = %d, want %d; body %s", flowAccounts.StatusCode(), http.StatusOK, flowAccounts.Body)
	}
	assertAccountIDs(t, flowAccounts.JSON200.Accounts, nil)
	balances, err := client.REST().ListAccountBalancesWithResponse(context.Background(), nil)
	requireNoTransportError(t, "list changed account balances", err)
	if balances.StatusCode() != http.StatusOK {
		t.Fatalf("list changed account balances status = %d, want %d; body %s", balances.StatusCode(), http.StatusOK, balances.Body)
	}
	assertAccountBalances(t, balances.JSON200.Balances, []wantAccountBalance{{
		accountID: empty.JSON201.AccountId, currency: "USD", current: "0.00000000", currentBase: "0.00000000", posted: "0.00000000", unconvertedCount: 0,
	}})

	funding := scenario.AccountWithCurrency("accounts:TypeChange:Funding", "USD")
	feeProvider := scenario.Account("accounts:TypeChange:FeeProvider")
	feeCategory := scenario.CategoryWithIntent("accounts:TypeChange:Fee", httpclient.CategoryEconomicIntentExpense)
	fee := accountTypeChangeTransactionRequest(funding.AccountId, feeProvider.AccountId, feeCategory.CategoryId, "-5.00", "5.00")
	createdFee, err := client.REST().CreateTransactionWithResponse(context.Background(), fee)
	requireNoTransportError(t, "create fee transaction", err)
	if createdFee.StatusCode() != http.StatusCreated {
		t.Fatalf("create fee transaction status = %d, want %d; body %s", createdFee.StatusCode(), http.StatusCreated, createdFee.Body)
	}
	expenseCategory := scenario.CategoryWithIntent("accounts:TypeChange:Expense", httpclient.CategoryEconomicIntentExpense)
	postChangeWrite, err := client.REST().CreateTransactionWithResponse(context.Background(), accountTypeChangeTransactionRequest(funding.AccountId, feeProvider.AccountId, expenseCategory.CategoryId, "-1.00", "1.00"))
	requireNoTransportError(t, "create transaction after type change", err)
	if postChangeWrite.StatusCode() != http.StatusCreated {
		t.Fatalf("create transaction with flow account status = %d, want %d; body %s", postChangeWrite.StatusCode(), http.StatusCreated, postChangeWrite.Body)
	}

	merchant := scenario.Account("accounts:TypeChange:Merchant")
	createdExpense, err := client.REST().CreateTransactionWithResponse(context.Background(), accountTypeChangeTransactionRequest(funding.AccountId, merchant.AccountId, expenseCategory.CategoryId, "-7.00", "7.00"))
	requireNoTransportError(t, "create expense transaction", err)
	if createdExpense.StatusCode() != http.StatusCreated {
		t.Fatalf("create expense transaction status = %d, want %d; body %s", createdExpense.StatusCode(), http.StatusCreated, createdExpense.Body)
	}
	rejectedChange, err := client.REST().UpdateAccountWithResponse(context.Background(), merchant.AccountId, httpclient.UpdateAccountRequest{AccountType: &ownedType})
	requireNoTransportError(t, "reject invalid account type change", err)
	if rejectedChange.StatusCode() != http.StatusConflict {
		t.Fatalf("reject invalid account type change status = %d, want %d; body %s", rejectedChange.StatusCode(), http.StatusConflict, rejectedChange.Body)
	}
	if rejectedChange.JSON409 == nil || rejectedChange.JSON409.Error.Code != httpclient.APIErrorCodeConflict || rejectedChange.JSON409.Error.Message != "account type change would invalidate existing transaction records" {
		t.Fatalf("reject invalid account type change error = %+v, want stable conflict; body %s", rejectedChange.JSON409, rejectedChange.Body)
	}
	merchantRead, err := client.REST().GetAccountWithResponse(context.Background(), merchant.AccountId, nil)
	requireNoTransportError(t, "read rejected account type change", err)
	if merchantRead.StatusCode() != http.StatusOK || merchantRead.JSON200.AccountType != httpclient.AccountTypeFlow {
		t.Fatalf("read rejected account type change = %+v, want flow; body %s", merchantRead.JSON200, merchantRead.Body)
	}
}

func accountTypeChangeTransactionRequest(fundingAccountID int64, counterpartyAccountID int64, categoryID int64, fundingAmount string, counterpartyAmount string) httpclient.CreateTransactionRequest {
	return httpclient.CreateTransactionRequest{
		InitiatedDate: apptest.Date("2024-06-01"),
		Records: []httpclient.CreateJournalRecordRequest{
			{
				AccountId: fundingAccountID, Currency: "USD", Amount: fundingAmount,
				Settlement:           apptest.PostedSettlement(),
				ReconciliationStatus: httpclient.Reconciled, Source: httpclient.WritableSourceManual,
			},
			{
				AccountId: counterpartyAccountID, CategoryId: apptest.Int64Ptr(categoryID), Currency: "USD", Amount: counterpartyAmount,
				ReconciliationStatus: httpclient.Reconciled, Source: httpclient.WritableSourceManual,
			},
		},
	}
}

func TestAccountCurrencyTransitionsBoundary(t *testing.T) {
	client := newSharedClient(t)
	scenario := client.Scenario()
	account := scenario.AccountWithType("checking:CurrencyTransitions", httpclient.WritableAccountTypeOwned)
	merchant := scenario.AccountWithType("expense:CurrencyTransitions", httpclient.WritableAccountTypeFlow)
	category := scenario.Category("CurrencyTransitions")

	usd := "USD"
	eur := "EUR"
	updated := client.SetAccountCurrency(account.AccountId, &usd)
	if updated.Currency == nil || *updated.Currency != usd {
		t.Fatalf("multi-to-single currency = %v, want USD", updated.Currency)
	}
	updated = client.SetAccountCurrency(account.AccountId, &eur)
	if updated.Currency == nil || *updated.Currency != eur {
		t.Fatalf("single-to-single without records currency = %v, want EUR", updated.Currency)
	}
	updated = client.SetAccountCurrency(account.AccountId, nil)
	if updated.Currency != nil {
		t.Fatalf("single-to-multi currency = %v, want nil", updated.Currency)
	}

	transaction := createBalanceTransaction(
		t,
		client,
		account.AccountId,
		merchant.AccountId,
		category.CategoryId,
		"USD",
		"-10.00",
		"10.00",
		balanceStatePosted,
	)
	client.SetAccountCurrency(account.AccountId, &usd)

	rejected, err := client.REST().UpdateAccountWithResponse(context.Background(), account.AccountId, httpclient.UpdateAccountRequest{
		Currency: nullable.NewNullableWithValue(eur),
	})
	if err != nil {
		t.Fatalf("reject single currency change request: %v", err)
	}
	if rejected.StatusCode() != http.StatusConflict {
		t.Fatalf("single currency change status = %d, want %d; body %s", rejected.StatusCode(), http.StatusConflict, rejected.Body)
	}

	client.SetAccountCurrency(account.AccountId, nil)
	rejected, err = client.REST().UpdateAccountWithResponse(context.Background(), account.AccountId, httpclient.UpdateAccountRequest{
		Currency: nullable.NewNullableWithValue(eur),
	})
	if err != nil {
		t.Fatalf("reject multi-to-single mismatch request: %v", err)
	}
	if rejected.StatusCode() != http.StatusConflict {
		t.Fatalf("multi-to-single mismatch status = %d, want %d; body %s", rejected.StatusCode(), http.StatusConflict, rejected.Body)
	}

	replacementAccount := scenario.AccountWithType("checking:CurrencyTransitionReplacement", httpclient.WritableAccountTypeOwned)
	replacement, err := client.ReplaceTransactionRetainingRecords(
		context.Background(),
		transaction.JSON201,
		accountTypeChangeTransactionRequest(
			replacementAccount.AccountId,
			merchant.AccountId,
			category.CategoryId,
			"-10.00",
			"10.00",
		),
	)
	if err != nil {
		t.Fatalf("replace transaction away from account request: %v", err)
	}
	if replacement.StatusCode() != http.StatusOK {
		t.Fatalf("replace transaction away from account status = %d, want %d; body %s", replacement.StatusCode(), http.StatusOK, replacement.Body)
	}
	client.SetAccountCurrency(account.AccountId, &eur)
}

func TestAccountCreditLimitHistoryLocksCurrencyTransitions(t *testing.T) {
	client := newSharedClient(t)
	account := client.Scenario().AccountWithCurrency("credit:CurrencyTransitions", "USD")
	usd := "USD"
	eur := "EUR"

	assertCurrencyConflict := func(currency nullable.Nullable[string]) {
		t.Helper()

		rejected, err := client.REST().UpdateAccountWithResponse(context.Background(), account.AccountId, httpclient.UpdateAccountRequest{
			Currency: currency,
		})
		if err != nil {
			t.Fatalf("reject account currency change request: %v", err)
		}
		if rejected.StatusCode() != http.StatusConflict {
			t.Fatalf("account currency change status = %d, want %d; body %s", rejected.StatusCode(), http.StatusConflict, rejected.Body)
		}
		if rejected.JSON409 == nil || rejected.JSON409.Error.Code != httpclient.APIErrorCodeConflict {
			t.Fatalf("account currency change error = %+v, want conflict; body %s", rejected.JSON409, rejected.Body)
		}
		if rejected.JSON409.Error.Message != "account currency cannot change while active credit limit history exists" {
			t.Fatalf("account currency change message = %q, want credit-limit-history conflict", rejected.JSON409.Error.Message)
		}
	}

	active := createCreditLimitHistory(t, client, account.AccountId, "5000.00", "2024-01-01")
	remaining := createCreditLimitHistory(t, client, account.AccountId, "5500.00", "2024-06-01")
	featured := true
	omittedCurrency, err := client.REST().UpdateAccountWithResponse(context.Background(), account.AccountId, httpclient.UpdateAccountRequest{
		IsFeatured: &featured,
	})
	if err != nil {
		t.Fatalf("update account while omitting currency request: %v", err)
	}
	if omittedCurrency.StatusCode() != http.StatusOK {
		t.Fatalf("update account while omitting currency status = %d, want %d; body %s", omittedCurrency.StatusCode(), http.StatusOK, omittedCurrency.Body)
	}
	if omittedCurrency.JSON200.Currency == nil || *omittedCurrency.JSON200.Currency != usd {
		t.Fatalf("account currency after omitted update = %v, want USD", omittedCurrency.JSON200.Currency)
	}
	if !omittedCurrency.JSON200.IsFeatured {
		t.Fatal("account featured after omitted currency update = false, want true")
	}

	updated := client.SetAccountCurrency(account.AccountId, &usd)
	if updated.Currency == nil || *updated.Currency != usd {
		t.Fatalf("same-value account currency = %v, want USD", updated.Currency)
	}
	assertCurrencyConflict(nullable.NewNullNullable[string]())
	assertCurrencyConflict(nullable.NewNullableWithValue(eur))
	deleteCreditLimitHistory(t, client, active.JSON201.CreditLimitHistoryId)
	assertCurrencyConflict(nullable.NewNullNullable[string]())
	assertCurrencyConflict(nullable.NewNullableWithValue(eur))
	deleteCreditLimitHistory(t, client, remaining.JSON201.CreditLimitHistoryId)

	future := createCreditLimitHistory(t, client, account.AccountId, "6000.00", "2099-01-01")
	assertCurrencyConflict(nullable.NewNullNullable[string]())
	assertCurrencyConflict(nullable.NewNullableWithValue(eur))
	deleteCreditLimitHistory(t, client, future.JSON201.CreditLimitHistoryId)

	updated = client.SetAccountCurrency(account.AccountId, nil)
	if updated.Currency != nil {
		t.Fatalf("currency after tombstoning all credit limit history = %v, want nil", updated.Currency)
	}
	updated = client.SetAccountCurrency(account.AccountId, &eur)
	if updated.Currency == nil || *updated.Currency != eur {
		t.Fatalf("currency after tombstoning all credit limit history = %v, want EUR", updated.Currency)
	}
}

func TestAccountBalancesBoundary(t *testing.T) {
	client := newSharedClient(t)
	scenario := client.Scenario()

	checking := scenario.AccountWithCurrency("checking:Balances:Primary", "EUR")
	savings := scenario.AccountWithType("savings:Balances:Reserve", httpclient.WritableAccountTypeOwned)
	travel := scenario.AccountWithType("cash:Travel", httpclient.WritableAccountTypeOwned)
	party := scenario.AccountWithType("people:Balances:Jordan", httpclient.WritableAccountTypeParty)
	merchant := scenario.AccountWithType("merchant:Balances", httpclient.WritableAccountTypeFlow)
	expenseCategory := scenario.Category("BalanceTests:Expense")
	incomeCategory := scenario.CategoryWithIntent("BalanceTests:Income", httpclient.CategoryEconomicIntentIncome)
	hiddenValue := true
	hidden, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "checking:Balances:Hidden",
		AccountType: httpclient.WritableAccountTypeOwned,
		IsHidden:    &hiddenValue,
		Currency:    ptrTo("USD"),
	})
	if err != nil {
		t.Fatalf("hidden balance account request: %v", err)
	}
	if hidden.StatusCode() != http.StatusCreated {
		t.Fatalf("hidden balance account status = %d, want %d; body %s", hidden.StatusCode(), http.StatusCreated, hidden.Body)
	}

	createBalanceTransactionWithAmountBase(t, client, checking.AccountId, merchant.AccountId, expenseCategory.CategoryId, "EUR", "-100.00", "100.00", "-110.00", "110.00", balanceStatePosted)
	createBalanceTransactionWithAmountBase(t, client, checking.AccountId, merchant.AccountId, expenseCategory.CategoryId, "EUR", "-25.00", "25.00", "-27.50", "27.50", balanceStatePending)
	createBalanceTransaction(t, client, checking.AccountId, merchant.AccountId, expenseCategory.CategoryId, "EUR", "-10.00", "10.00", balanceStatePosted)
	createBalanceTransaction(t, client, checking.AccountId, merchant.AccountId, expenseCategory.CategoryId, "EUR", "-5.00", "5.00", balanceStateCancelled)
	createBalanceTransactionWithAmountBase(t, client, travel.AccountId, merchant.AccountId, incomeCategory.CategoryId, "USD", "2.00", "-2.00", "2.50", "-2.50", balanceStatePosted)
	createBalanceTransactionWithAmountBase(t, client, travel.AccountId, merchant.AccountId, incomeCategory.CategoryId, "EUR", "3.00", "-3.00", "3.30", "-3.30", balanceStatePosted)
	createBalanceTransaction(t, client, savings.AccountId, merchant.AccountId, expenseCategory.CategoryId, "EUR", "-7.00", "7.00", balanceStateCancelled)
	createBalanceTransactionWithAmountBase(t, client, hidden.JSON201.AccountId, merchant.AccountId, expenseCategory.CategoryId, "USD", "-9.00", "9.00", "-9.00", "9.00", balanceStatePosted)
	createTransaction(t, client, classificationRequest(
		semanticRecord(savings.AccountId, "-4.00", "USD", nil),
		semanticRecord(party.AccountId, "4.00", "USD", nil),
	))
	deletedTransaction := createBalanceTransaction(t, client, checking.AccountId, merchant.AccountId, expenseCategory.CategoryId, "EUR", "-11.00", "11.00", balanceStatePosted)
	deleted, err := client.REST().DeleteTransactionWithResponse(context.Background(), deletedTransaction.JSON201.TransactionId)
	if err != nil {
		t.Fatalf("delete balance transaction request: %v", err)
	}
	if deleted.StatusCode() != http.StatusNoContent {
		t.Fatalf("delete balance transaction status = %d, want %d; body %s", deleted.StatusCode(), http.StatusNoContent, deleted.Body)
	}

	balances, err := client.REST().ListAccountBalancesWithResponse(context.Background(), nil)
	if err != nil {
		t.Fatalf("list account balances request: %v", err)
	}
	if balances.StatusCode() != http.StatusOK {
		t.Fatalf("list account balances status = %d, want %d; body %s", balances.StatusCode(), http.StatusOK, balances.Body)
	}
	assertAccountBalances(t, balances.JSON200.Balances, []wantAccountBalance{
		{accountID: checking.AccountId, currency: "EUR", current: "-135.00000000", currentBase: "-137.50000000", posted: "-110.00000000", unconvertedCount: 1},
		{accountID: savings.AccountId, currency: "USD", current: "-4.00000000", currentBase: "-4.00000000", posted: "-4.00000000", unconvertedCount: 0},
		{accountID: travel.AccountId, currency: "EUR", current: "3.00000000", currentBase: "3.30000000", posted: "3.00000000", unconvertedCount: 0},
		{accountID: travel.AccountId, currency: "USD", current: "2.00000000", currentBase: "2.50000000", posted: "2.00000000", unconvertedCount: 0},
		{accountID: party.AccountId, currency: "USD", current: "4.00000000", currentBase: "4.00000000", posted: "4.00000000", unconvertedCount: 0},
	})

	includeHidden, err := client.REST().ListAccountBalancesWithResponse(context.Background(), &httpclient.ListAccountBalancesParams{IncludeHidden: &hiddenValue})
	if err != nil {
		t.Fatalf("include hidden account balances request: %v", err)
	}
	if includeHidden.StatusCode() != http.StatusOK {
		t.Fatalf("include hidden account balances status = %d, want %d; body %s", includeHidden.StatusCode(), http.StatusOK, includeHidden.Body)
	}
	assertAccountBalances(t, includeHidden.JSON200.Balances, []wantAccountBalance{
		{accountID: checking.AccountId, currency: "EUR", current: "-135.00000000", currentBase: "-137.50000000", posted: "-110.00000000", unconvertedCount: 1},
		{accountID: savings.AccountId, currency: "USD", current: "-4.00000000", currentBase: "-4.00000000", posted: "-4.00000000", unconvertedCount: 0},
		{accountID: travel.AccountId, currency: "EUR", current: "3.00000000", currentBase: "3.30000000", posted: "3.00000000", unconvertedCount: 0},
		{accountID: travel.AccountId, currency: "USD", current: "2.00000000", currentBase: "2.50000000", posted: "2.00000000", unconvertedCount: 0},
		{accountID: party.AccountId, currency: "USD", current: "4.00000000", currentBase: "4.00000000", posted: "4.00000000", unconvertedCount: 0},
		{accountID: hidden.JSON201.AccountId, currency: "USD", current: "-9.00000000", currentBase: "-9.00000000", posted: "-9.00000000", unconvertedCount: 0},
	})

	hiddenAccountIDs := []int64{hidden.JSON201.AccountId}
	filteredHidden, err := client.REST().ListAccountBalancesWithResponse(context.Background(), &httpclient.ListAccountBalancesParams{
		AccountIds:    &hiddenAccountIDs,
		IncludeHidden: &hiddenValue,
	})
	if err != nil {
		t.Fatalf("filtered hidden account balances request: %v", err)
	}
	if filteredHidden.StatusCode() != http.StatusOK {
		t.Fatalf("filtered hidden account balances status = %d, want %d; body %s", filteredHidden.StatusCode(), http.StatusOK, filteredHidden.Body)
	}
	assertAccountBalances(t, filteredHidden.JSON200.Balances, []wantAccountBalance{
		{accountID: hidden.JSON201.AccountId, currency: "USD", current: "-9.00000000", currentBase: "-9.00000000", posted: "-9.00000000", unconvertedCount: 0},
	})

	accountIDs := []int64{travel.AccountId, merchant.AccountId}
	filtered, err := client.REST().ListAccountBalancesWithResponse(context.Background(), &httpclient.ListAccountBalancesParams{AccountIds: &accountIDs})
	if err != nil {
		t.Fatalf("filtered account balances request: %v", err)
	}
	if filtered.StatusCode() != http.StatusOK {
		t.Fatalf("filtered account balances status = %d, want %d; body %s", filtered.StatusCode(), http.StatusOK, filtered.Body)
	}
	assertAccountBalances(t, filtered.JSON200.Balances, []wantAccountBalance{
		{accountID: travel.AccountId, currency: "EUR", current: "3.00000000", currentBase: "3.30000000", posted: "3.00000000", unconvertedCount: 0},
		{accountID: travel.AccountId, currency: "USD", current: "2.00000000", currentBase: "2.50000000", posted: "2.00000000", unconvertedCount: 0},
	})

	emptyAccountIDs := []int64{merchant.AccountId}
	empty, err := client.REST().ListAccountBalancesWithResponse(context.Background(), &httpclient.ListAccountBalancesParams{AccountIds: &emptyAccountIDs})
	if err != nil {
		t.Fatalf("empty account balances request: %v", err)
	}
	if empty.StatusCode() != http.StatusOK {
		t.Fatalf("empty account balances status = %d, want %d; body %s", empty.StatusCode(), http.StatusOK, empty.Body)
	}
	assertAccountBalances(t, empty.JSON200.Balances, nil)

	invalid, err := client.REST().ListAccountBalancesWithResponse(context.Background(), nil, apptest.ReplaceRawQuery("account_ids=0"))
	if err != nil {
		t.Fatalf("invalid account balances request: %v", err)
	}
	if invalid.StatusCode() != http.StatusBadRequest {
		t.Fatalf("invalid account balances status = %d, want %d; body %s", invalid.StatusCode(), http.StatusBadRequest, invalid.Body)
	}
	if invalid.JSON400 == nil || invalid.JSON400.Error.Code != httpclient.APIErrorCodeInvalidRequest || invalid.JSON400.Error.Message != "query parameter \"account_ids\" is invalid: number must be at least 1" {
		t.Fatalf("invalid account balances error = %+v, want existing invalid_request query validation message; body %s", invalid.JSON400, invalid.Body)
	}

	missingAccountIDs := []int64{999999}
	missing, err := client.REST().ListAccountBalancesWithResponse(context.Background(), &httpclient.ListAccountBalancesParams{AccountIds: &missingAccountIDs})
	if err != nil {
		t.Fatalf("missing account balances request: %v", err)
	}
	if missing.StatusCode() != http.StatusBadRequest {
		t.Fatalf("missing account balances status = %d, want %d; body %s", missing.StatusCode(), http.StatusBadRequest, missing.Body)
	}
	if missing.JSON400 == nil || missing.JSON400.Error.Code != httpclient.APIErrorCodeInvalidRequest {
		t.Fatalf("missing account balances error = %+v, want invalid_request; body %s", missing.JSON400, missing.Body)
	}

	tombstoned, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "checking:Balances:Tombstoned",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    ptrTo("USD"),
	})
	if err != nil {
		t.Fatalf("tombstoned balance account create request: %v", err)
	}
	if tombstoned.StatusCode() != http.StatusCreated {
		t.Fatalf("tombstoned balance account create status = %d, want %d; body %s", tombstoned.StatusCode(), http.StatusCreated, tombstoned.Body)
	}
	deleteAccount(t, client, tombstoned.JSON201.AccountId)
	tombstonedAccountIDs := []int64{tombstoned.JSON201.AccountId}
	tombstonedBalance, err := client.REST().ListAccountBalancesWithResponse(context.Background(), &httpclient.ListAccountBalancesParams{AccountIds: &tombstonedAccountIDs})
	if err != nil {
		t.Fatalf("tombstoned account balances request: %v", err)
	}
	if tombstonedBalance.StatusCode() != http.StatusBadRequest {
		t.Fatalf("tombstoned account balances status = %d, want %d; body %s", tombstonedBalance.StatusCode(), http.StatusBadRequest, tombstonedBalance.Body)
	}
	if tombstonedBalance.JSON400 == nil || tombstonedBalance.JSON400.Error.Code != httpclient.APIErrorCodeInvalidRequest {
		t.Fatalf("tombstoned account balances error = %+v, want invalid_request; body %s", tombstonedBalance.JSON400, tombstonedBalance.Body)
	}
}

func TestAccountBalancesIncludeCurrentCreditLimits(t *testing.T) {
	clock := apptest.NewFakeClock(apptest.Timestamp("2026-07-04T12:00:00Z"))
	client := newSharedClient(t, apptest.WithClock(clock))
	scenario := client.Scenario()

	card := scenario.AccountWithCurrency("cards:Balances:Rewards", "USD")
	backupCard := scenario.AccountWithCurrency("cards:Balances:Backup", "USD")
	positiveCard := scenario.AccountWithCurrency("cards:Balances:Positive", "USD")
	noHistory := scenario.AccountWithCurrency("checking:Balances:NoLimit", "USD")
	merchant := scenario.AccountWithType("merchant:Balances:Credit", httpclient.WritableAccountTypeFlow)
	expenseCategory := scenario.Category("BalanceTests:Credit")

	createCreditLimitHistory(t, client, card.AccountId, "5000.00", "2026-01-01")
	createCreditLimitHistory(t, client, card.AccountId, "7000.00", "2026-07-03")
	createCreditLimitHistory(t, client, card.AccountId, "9000.00", "2026-07-05")
	tombstoned := createCreditLimitHistory(t, client, card.AccountId, "8000.00", "2026-07-04")
	deleteCreditLimitHistory(t, client, tombstoned.JSON201.CreditLimitHistoryId)
	createCreditLimitHistory(t, client, backupCard.AccountId, "3000.00", "2026-06-01")
	createCreditLimitHistory(t, client, positiveCard.AccountId, "1000.00", "2026-06-01")
	createBalanceTransaction(t, client, card.AccountId, merchant.AccountId, expenseCategory.CategoryId, "USD", "-1000.00", "1000.00", balanceStatePosted)
	createBalanceTransaction(t, client, card.AccountId, merchant.AccountId, expenseCategory.CategoryId, "USD", "-500.00", "500.00", balanceStatePending)
	createBalanceTransaction(t, client, card.AccountId, merchant.AccountId, expenseCategory.CategoryId, "USD", "-200.00", "200.00", balanceStateCancelled)
	createBalanceTransaction(t, client, backupCard.AccountId, merchant.AccountId, expenseCategory.CategoryId, "USD", "-3500.00", "3500.00", balanceStatePosted)
	createBalanceTransaction(t, client, positiveCard.AccountId, merchant.AccountId, expenseCategory.CategoryId, "USD", "200.00", "-200.00", balanceStatePosted)

	accountIDs := []int64{card.AccountId, backupCard.AccountId, positiveCard.AccountId, noHistory.AccountId}
	balances, err := client.REST().ListAccountBalancesWithResponse(context.Background(), &httpclient.ListAccountBalancesParams{AccountIds: &accountIDs})
	if err != nil {
		t.Fatalf("list account balances with credit limits request: %v", err)
	}
	if balances.StatusCode() != http.StatusOK {
		t.Fatalf("list account balances with credit limits status = %d, want %d; body %s", balances.StatusCode(), http.StatusOK, balances.Body)
	}
	assertAccountBalances(t, balances.JSON200.Balances, []wantAccountBalance{
		{accountID: card.AccountId, currency: "USD", current: "-1500.00000000", creditLimit: ptrTo("7000.00000000"), remainingCredit: ptrTo("5500.00000000"), currentBase: "-1500.00000000", posted: "-1000.00000000", unconvertedCount: 0},
		{accountID: backupCard.AccountId, currency: "USD", current: "-3500.00000000", creditLimit: ptrTo("3000.00000000"), remainingCredit: ptrTo("-500.00000000"), currentBase: "-3500.00000000", posted: "-3500.00000000", unconvertedCount: 0},
		{accountID: positiveCard.AccountId, currency: "USD", current: "200.00000000", creditLimit: ptrTo("1000.00000000"), remainingCredit: ptrTo("1200.00000000"), currentBase: "200.00000000", posted: "200.00000000", unconvertedCount: 0},
		{accountID: noHistory.AccountId, currency: "USD", current: "0.00000000", currentBase: "0.00000000", posted: "0.00000000", unconvertedCount: 0},
	})
}

func TestAccountBalancesUseLocalCivilDateForCurrentCreditLimits(t *testing.T) {
	localZone := time.FixedZone("local-test", -7*60*60)
	clock := apptest.NewFakeClock(time.Date(2026, 7, 4, 23, 30, 0, 0, localZone))
	client := newSharedClient(t, apptest.WithClock(clock))
	scenario := client.Scenario()

	card := scenario.AccountWithCurrency("cards:Balances:LocalToday", "USD")

	createCreditLimitHistory(t, client, card.AccountId, "4000.00", "2026-07-04")
	createCreditLimitHistory(t, client, card.AccountId, "5000.00", "2026-07-05")

	accountIDs := []int64{card.AccountId}
	balances, err := client.REST().ListAccountBalancesWithResponse(context.Background(), &httpclient.ListAccountBalancesParams{AccountIds: &accountIDs})
	if err != nil {
		t.Fatalf("list account balances with local-date credit limit request: %v", err)
	}
	if balances.StatusCode() != http.StatusOK {
		t.Fatalf("list account balances with local-date credit limit status = %d, want %d; body %s", balances.StatusCode(), http.StatusOK, balances.Body)
	}
	assertAccountBalances(t, balances.JSON200.Balances, []wantAccountBalance{
		{accountID: card.AccountId, currency: "USD", current: "0.00000000", creditLimit: ptrTo("4000.00000000"), remainingCredit: ptrTo("4000.00000000"), currentBase: "0.00000000", posted: "0.00000000", unconvertedCount: 0},
	})
}

func TestAccountRejectsDuplicateActiveFQN(t *testing.T) {
	client := newSharedClient(t)

	currency := "USD"
	first, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "cash:Wallet",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &currency,
	})
	if err != nil {
		t.Fatalf("first create request: %v", err)
	}
	if first.StatusCode() != http.StatusCreated {
		t.Fatalf("first create status = %d, want %d; body %s", first.StatusCode(), http.StatusCreated, first.Body)
	}

	duplicate, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "cash:Wallet",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &currency,
	})
	if err != nil {
		t.Fatalf("duplicate request: %v", err)
	}
	if duplicate.StatusCode() != http.StatusConflict {
		t.Fatalf("duplicate status = %d, want %d; body %s", duplicate.StatusCode(), http.StatusConflict, duplicate.Body)
	}
	if duplicate.JSON409.Error.Code != httpclient.APIErrorCodeConflict {
		t.Fatalf("duplicate code = %q, want %q", duplicate.JSON409.Error.Code, httpclient.APIErrorCodeConflict)
	}

	deleted, err := client.REST().DeleteAccountWithResponse(context.Background(), first.JSON201.AccountId)
	if err != nil {
		t.Fatalf("delete request: %v", err)
	}
	if deleted.StatusCode() != http.StatusNoContent {
		t.Fatalf("delete status = %d, want %d; body %s", deleted.StatusCode(), http.StatusNoContent, deleted.Body)
	}

	recreated, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "cash:Wallet",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &currency,
	})
	if err != nil {
		t.Fatalf("recreate request: %v", err)
	}
	if recreated.StatusCode() != http.StatusCreated {
		t.Fatalf("recreate status = %d, want %d; body %s", recreated.StatusCode(), http.StatusCreated, recreated.Body)
	}
}

func TestAccountRejectsHierarchyFQNConflict(t *testing.T) {
	client := newSharedClient(t)
	currency := "USD"

	leaf, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "HierarchyAccount:Leaf",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &currency,
	})
	if err != nil {
		t.Fatalf("leaf create request: %v", err)
	}
	if leaf.StatusCode() != http.StatusCreated {
		t.Fatalf("leaf create status = %d, want %d; body %s", leaf.StatusCode(), http.StatusCreated, leaf.Body)
	}

	lookalike, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "HierarchyAccount:Leafish:Child",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &currency,
	})
	if err != nil {
		t.Fatalf("lookalike create request: %v", err)
	}
	if lookalike.StatusCode() != http.StatusCreated {
		t.Fatalf("lookalike create status = %d, want %d; body %s", lookalike.StatusCode(), http.StatusCreated, lookalike.Body)
	}

	extendsLeaf, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "HierarchyAccount:Leaf:Child",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &currency,
	})
	if err != nil {
		t.Fatalf("extends leaf request: %v", err)
	}
	if extendsLeaf.StatusCode() != http.StatusConflict {
		t.Fatalf("extends leaf status = %d, want %d; body %s", extendsLeaf.StatusCode(), http.StatusConflict, extendsLeaf.Body)
	}
	if extendsLeaf.JSON409.Error.Code != httpclient.APIErrorCodeConflict {
		t.Fatalf("extends leaf code = %q, want %q", extendsLeaf.JSON409.Error.Code, httpclient.APIErrorCodeConflict)
	}

	child, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "HierarchyAccount:Group:Child",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &currency,
	})
	if err != nil {
		t.Fatalf("child create request: %v", err)
	}
	if child.StatusCode() != http.StatusCreated {
		t.Fatalf("child create status = %d, want %d; body %s", child.StatusCode(), http.StatusCreated, child.Body)
	}

	prefixesChild, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "HierarchyAccount:Group",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &currency,
	})
	if err != nil {
		t.Fatalf("prefixes child request: %v", err)
	}
	if prefixesChild.StatusCode() != http.StatusConflict {
		t.Fatalf("prefixes child status = %d, want %d; body %s", prefixesChild.StatusCode(), http.StatusConflict, prefixesChild.Body)
	}
	if prefixesChild.JSON409.Error.Code != httpclient.APIErrorCodeConflict {
		t.Fatalf("prefixes child code = %q, want %q", prefixesChild.JSON409.Error.Code, httpclient.APIErrorCodeConflict)
	}
}

func TestAccountRejectsHierarchyFQNConflictAgainstStoredState(t *testing.T) {
	schema := apptest.AccountingSchemaName(t, "account_hierarchy_stored_state")
	currency := "USD"

	setup := newSharedClient(t, apptest.WithAccountingSchema(schema))
	leaf, err := setup.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "PersistedHierarchy:Leaf",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &currency,
	})
	if err != nil {
		t.Fatalf("leaf create request: %v", err)
	}
	if leaf.StatusCode() != http.StatusCreated {
		t.Fatalf("leaf create status = %d, want %d; body %s", leaf.StatusCode(), http.StatusCreated, leaf.Body)
	}
	setup.Close()

	storedState := newSharedClient(t, apptest.WithAccountingSchema(schema))
	extendsStoredLeaf, err := storedState.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "PersistedHierarchy:Leaf:Child",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &currency,
	})
	if err != nil {
		t.Fatalf("extends stored leaf request: %v", err)
	}
	if extendsStoredLeaf.StatusCode() != http.StatusConflict {
		t.Fatalf("extends stored leaf status = %d, want %d; body %s", extendsStoredLeaf.StatusCode(), http.StatusConflict, extendsStoredLeaf.Body)
	}
	if extendsStoredLeaf.JSON409.Error.Code != httpclient.APIErrorCodeConflict {
		t.Fatalf("extends stored leaf code = %q, want %q", extendsStoredLeaf.JSON409.Error.Code, httpclient.APIErrorCodeConflict)
	}
}

func TestAccountAllowsHierarchyPrefixReuseAfterTombstone(t *testing.T) {
	client := newSharedClient(t)
	currency := "USD"

	leaf, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "TombstonedHierarchy:Leaf",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &currency,
	})
	if err != nil {
		t.Fatalf("leaf create request: %v", err)
	}
	if leaf.StatusCode() != http.StatusCreated {
		t.Fatalf("leaf create status = %d, want %d; body %s", leaf.StatusCode(), http.StatusCreated, leaf.Body)
	}
	deleteAccount(t, client, leaf.JSON201.AccountId)

	childAfterDeletedLeaf, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "TombstonedHierarchy:Leaf:Child",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &currency,
	})
	if err != nil {
		t.Fatalf("child after deleted leaf request: %v", err)
	}
	if childAfterDeletedLeaf.StatusCode() != http.StatusCreated {
		t.Fatalf("child after deleted leaf status = %d, want %d; body %s", childAfterDeletedLeaf.StatusCode(), http.StatusCreated, childAfterDeletedLeaf.Body)
	}

	child, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "TombstonedHierarchy:Group:Child",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &currency,
	})
	if err != nil {
		t.Fatalf("child create request: %v", err)
	}
	if child.StatusCode() != http.StatusCreated {
		t.Fatalf("child create status = %d, want %d; body %s", child.StatusCode(), http.StatusCreated, child.Body)
	}
	deleteAccount(t, client, child.JSON201.AccountId)

	parentAfterDeletedChild, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "TombstonedHierarchy:Group",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &currency,
	})
	if err != nil {
		t.Fatalf("parent after deleted child request: %v", err)
	}
	if parentAfterDeletedChild.StatusCode() != http.StatusCreated {
		t.Fatalf("parent after deleted child status = %d, want %d; body %s", parentAfterDeletedChild.StatusCode(), http.StatusCreated, parentAfterDeletedChild.Body)
	}
}

func TestAccountAcceptsCryptoCurrencyBoundary(t *testing.T) {
	client := newSharedClient(t)

	currency := "C::ETHEREUM-LONG-TOKEN"
	created, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "crypto:Wallet:Cold",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &currency,
	})
	if err != nil {
		t.Fatalf("crypto currency request: %v", err)
	}
	if created.StatusCode() != http.StatusCreated {
		t.Fatalf("crypto currency status = %d, want %d; body %s", created.StatusCode(), http.StatusCreated, created.Body)
	}
	if created.JSON201.Currency == nil || *created.JSON201.Currency != currency {
		t.Fatalf("currency = %v, want %s", created.JSON201.Currency, currency)
	}
}

func TestAccountValidationErrors(t *testing.T) {
	client := newSharedClient(t)

	unknownCurrencyValue := "ZZZ"
	unknownCurrency, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "checking:Unknown",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &unknownCurrencyValue,
	})
	if err != nil {
		t.Fatalf("unknown currency request: %v", err)
	}
	if unknownCurrency.StatusCode() != http.StatusBadRequest {
		t.Fatalf("unknown currency status = %d, want %d; body %s", unknownCurrency.StatusCode(), http.StatusBadRequest, unknownCurrency.Body)
	}

	invalidCurrencyValue := "usd"
	invalidCurrency, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "checking:Chase",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &invalidCurrencyValue,
	})
	if err != nil {
		t.Fatalf("invalid currency request: %v", err)
	}
	if invalidCurrency.StatusCode() != http.StatusBadRequest {
		t.Fatalf("invalid currency status = %d, want %d; body %s", invalidCurrency.StatusCode(), http.StatusBadRequest, invalidCurrency.Body)
	}
	if invalidCurrency.JSON400.Error.Code != httpclient.APIErrorCodeInvalidRequest {
		t.Fatalf("invalid currency code = %q, want %q", invalidCurrency.JSON400.Error.Code, httpclient.APIErrorCodeInvalidRequest)
	}

	nonASCIICurrencyValue := "ÅB"
	nonASCIICurrency, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "checking:CreditUnion",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &nonASCIICurrencyValue,
	})
	if err != nil {
		t.Fatalf("non-ASCII currency request: %v", err)
	}
	if nonASCIICurrency.StatusCode() != http.StatusBadRequest {
		t.Fatalf("non-ASCII currency status = %d, want %d; body %s", nonASCIICurrency.StatusCode(), http.StatusBadRequest, nonASCIICurrency.Body)
	}

	externalID := "acct-123"
	missingExternalSystem, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "checking:Chase",
		AccountType: httpclient.WritableAccountTypeOwned,
		ExternalId:  &externalID,
	})
	if err != nil {
		t.Fatalf("missing external system request: %v", err)
	}
	if missingExternalSystem.StatusCode() != http.StatusBadRequest {
		t.Fatalf("missing external system status = %d, want %d; body %s", missingExternalSystem.StatusCode(), http.StatusBadRequest, missingExternalSystem.Body)
	}

	currency := "USD"
	validAccount, err := client.REST().CreateAccountWithResponse(context.Background(), httpclient.CreateAccountRequest{
		Fqn:         "checking:PatchTarget",
		AccountType: httpclient.WritableAccountTypeOwned,
		Currency:    &currency,
	})
	if err != nil {
		t.Fatalf("valid account create request: %v", err)
	}
	if validAccount.StatusCode() != http.StatusCreated {
		t.Fatalf("valid account create status = %d, want %d; body %s", validAccount.StatusCode(), http.StatusCreated, validAccount.Body)
	}
	unknownCurrencyUpdate, err := client.REST().UpdateAccountWithResponse(context.Background(), validAccount.JSON201.AccountId, httpclient.UpdateAccountRequest{
		Currency: nullable.NewNullableWithValue(unknownCurrencyValue),
	})
	if err != nil {
		t.Fatalf("unknown currency update request: %v", err)
	}
	if unknownCurrencyUpdate.StatusCode() != http.StatusBadRequest {
		t.Fatalf("unknown currency update status = %d, want %d; body %s", unknownCurrencyUpdate.StatusCode(), http.StatusBadRequest, unknownCurrencyUpdate.Body)
	}
	if unknownCurrencyUpdate.JSON400.Error.Code != httpclient.APIErrorCodeInvalidRequest {
		t.Fatalf("unknown currency update code = %q, want %q", unknownCurrencyUpdate.JSON400.Error.Code, httpclient.APIErrorCodeInvalidRequest)
	}
	patchExternalID := "acct-only"
	partialExternalIdentifiers, err := client.REST().UpdateAccountWithResponse(context.Background(), validAccount.JSON201.AccountId, httpclient.UpdateAccountRequest{
		ExternalId: nullable.NewNullableWithValue(patchExternalID),
	})
	if err != nil {
		t.Fatalf("partial external identifiers request: %v", err)
	}
	if partialExternalIdentifiers.StatusCode() != http.StatusBadRequest {
		t.Fatalf("partial external identifiers status = %d, want %d; body %s", partialExternalIdentifiers.StatusCode(), http.StatusBadRequest, partialExternalIdentifiers.Body)
	}

	missingAccountType, err := client.REST().CreateAccountWithBodyWithResponse(context.Background(), "application/json", apptest.JSONReader(map[string]any{
		"fqn": "checking:MissingType",
	}))
	if err != nil {
		t.Fatalf("missing account type request: %v", err)
	}
	if missingAccountType.StatusCode() != http.StatusBadRequest {
		t.Fatalf("missing account type status = %d, want %d; body %s", missingAccountType.StatusCode(), http.StatusBadRequest, missingAccountType.Body)
	}

	invalidAccountType, err := client.REST().CreateAccountWithBodyWithResponse(context.Background(), "application/json", apptest.JSONReader(map[string]any{
		"fqn":          "checking:InvalidType",
		"account_type": "unknown",
	}))
	if err != nil {
		t.Fatalf("invalid account type request: %v", err)
	}
	if invalidAccountType.StatusCode() != http.StatusBadRequest {
		t.Fatalf("invalid account type status = %d, want %d; body %s", invalidAccountType.StatusCode(), http.StatusBadRequest, invalidAccountType.Body)
	}

	missingHidden, err := client.REST().UpdateAccountWithBodyWithResponse(context.Background(), 1, "application/json", apptest.JSONReader(map[string]any{}))
	if err != nil {
		t.Fatalf("missing hidden request: %v", err)
	}
	if missingHidden.StatusCode() != http.StatusBadRequest {
		t.Fatalf("missing hidden status = %d, want %d; body %s", missingHidden.StatusCode(), http.StatusBadRequest, missingHidden.Body)
	}

	badQuery, err := client.REST().ListAccountsWithResponse(context.Background(), nil, apptest.ReplaceRawQuery("include_hidden=maybe"))
	if err != nil {
		t.Fatalf("bad query request: %v", err)
	}
	if badQuery.StatusCode() != http.StatusBadRequest {
		t.Fatalf("bad query status = %d, want %d; body %s", badQuery.StatusCode(), http.StatusBadRequest, badQuery.Body)
	}

	badFeaturedQuery, err := client.REST().ListAccountsWithResponse(context.Background(), nil, apptest.ReplaceRawQuery("is_featured=maybe"))
	if err != nil {
		t.Fatalf("bad featured query request: %v", err)
	}
	if badFeaturedQuery.StatusCode() != http.StatusBadRequest {
		t.Fatalf("bad featured query status = %d, want %d; body %s", badFeaturedQuery.StatusCode(), http.StatusBadRequest, badFeaturedQuery.Body)
	}

	badAccountTypeQuery, err := client.REST().ListAccountsWithResponse(context.Background(), nil, apptest.ReplaceRawQuery("account_type=unknown"))
	if err != nil {
		t.Fatalf("bad account type query request: %v", err)
	}
	if badAccountTypeQuery.StatusCode() != http.StatusBadRequest {
		t.Fatalf("bad account type query status = %d, want %d; body %s", badAccountTypeQuery.StatusCode(), http.StatusBadRequest, badAccountTypeQuery.Body)
	}

	extraField, err := client.REST().CreateAccountWithBodyWithResponse(context.Background(), "application/json", apptest.JSONReader(map[string]any{
		"fqn":          "checking:Chase",
		"account_type": "balance",
		"extraField":   true,
	}))
	if err != nil {
		t.Fatalf("extra field request: %v", err)
	}
	if extraField.StatusCode() != http.StatusBadRequest {
		t.Fatalf("extra field status = %d, want %d; body %s", extraField.StatusCode(), http.StatusBadRequest, extraField.Body)
	}
}

func assertAccountHierarchy(t *testing.T, account httpclient.Account, accountType httpclient.AccountType, parent string, name string, level int) {
	t.Helper()

	if account.AccountType != accountType {
		t.Fatalf("account_type = %q, want %q", account.AccountType, accountType)
	}
	if account.ParentFqn == nil || *account.ParentFqn != parent {
		t.Fatalf("parent_fqn = %v, want %q", account.ParentFqn, parent)
	}
	if account.Name != name {
		t.Fatalf("name = %q, want %q", account.Name, name)
	}
	if account.Level != level {
		t.Fatalf("level = %d, want %d", account.Level, level)
	}
}

func assertAccountIDs(t *testing.T, accounts []httpclient.Account, want []int64) {
	t.Helper()

	if len(accounts) != len(want) {
		t.Fatalf("account count = %d, want %d; accounts = %+v", len(accounts), len(want), accounts)
	}
	for i, account := range accounts {
		if account.AccountId != want[i] {
			t.Fatalf("account id at %d = %d, want %d; accounts = %+v", i, account.AccountId, want[i], accounts)
		}
	}
}

func assertAccountTypes(t *testing.T, accounts []httpclient.Account, want []httpclient.AccountType) {
	t.Helper()

	if len(accounts) != len(want) {
		t.Fatalf("account count = %d, want %d; accounts = %+v", len(accounts), len(want), accounts)
	}
	for i, account := range accounts {
		if account.AccountType != want[i] {
			t.Fatalf("account type at %d = %q, want %q; accounts = %+v", i, account.AccountType, want[i], accounts)
		}
	}
}

func accountTypes(values ...httpclient.AccountType) *[]httpclient.AccountType {
	return &values
}

func assertAccountFeatured(t *testing.T, accounts []httpclient.Account, want []bool) {
	t.Helper()

	if len(accounts) != len(want) {
		t.Fatalf("account count = %d, want %d; accounts = %+v", len(accounts), len(want), accounts)
	}
	for i, account := range accounts {
		if account.IsFeatured != want[i] {
			t.Fatalf("account is_featured at %d = %t, want %t; accounts = %+v", i, account.IsFeatured, want[i], accounts)
		}
	}
}

type balanceTransactionState string

const (
	balanceStatePosted    balanceTransactionState = "posted"
	balanceStatePending   balanceTransactionState = "pending"
	balanceStateCancelled balanceTransactionState = "cancelled"
)

func createBalanceTransaction(
	t *testing.T,
	client *apptest.Client,
	balanceAccountID int64,
	counterAccountID int64,
	categoryID int64,
	currency string,
	balanceAmount string,
	counterAmount string,
	state balanceTransactionState,
) *httpclient.CreateTransactionResponse {
	t.Helper()

	return createBalanceTransactionWithOptionalAmountBase(
		t,
		client,
		balanceAccountID,
		counterAccountID,
		categoryID,
		currency,
		balanceAmount,
		counterAmount,
		nil,
		nil,
		state,
	)
}

func createBalanceTransactionWithAmountBase(
	t *testing.T,
	client *apptest.Client,
	balanceAccountID int64,
	counterAccountID int64,
	categoryID int64,
	currency string,
	balanceAmount string,
	counterAmount string,
	balanceAmountBase string,
	counterAmountBase string,
	state balanceTransactionState,
) *httpclient.CreateTransactionResponse {
	t.Helper()

	return createBalanceTransactionWithOptionalAmountBase(
		t,
		client,
		balanceAccountID,
		counterAccountID,
		categoryID,
		currency,
		balanceAmount,
		counterAmount,
		&balanceAmountBase,
		&counterAmountBase,
		state,
	)
}

func createBalanceTransactionWithOptionalAmountBase(
	t *testing.T,
	client *apptest.Client,
	balanceAccountID int64,
	counterAccountID int64,
	categoryID int64,
	currency string,
	balanceAmount string,
	counterAmount string,
	balanceAmountBase *string,
	counterAmountBase *string,
	state balanceTransactionState,
) *httpclient.CreateTransactionResponse {
	t.Helper()

	settlement := apptest.PostedSettlement()
	if state == balanceStatePending || state == balanceStateCancelled {
		settlement = apptest.PendingSettlement()
	}

	created, err := client.REST().CreateTransactionWithResponse(context.Background(), httpclient.CreateTransactionRequest{
		InitiatedDate: apptest.Date("2024-03-10"),
		Records: []httpclient.CreateJournalRecordRequest{
			{
				AccountId:            balanceAccountID,
				Currency:             currency,
				Amount:               balanceAmount,
				AmountBase:           balanceAmountBase,
				Settlement:           settlement,
				ReconciliationStatus: httpclient.Reconciled,
				Source:               httpclient.WritableSourceManual,
			},
			{
				AccountId:            counterAccountID,
				Currency:             currency,
				Amount:               counterAmount,
				AmountBase:           counterAmountBase,
				CategoryId:           apptest.Int64Ptr(categoryID),
				ReconciliationStatus: httpclient.Reconciled,
				Source:               httpclient.WritableSourceManual,
			},
		},
	})
	if err != nil {
		t.Fatalf("create balance transaction request: %v", err)
	}
	if created.StatusCode() != http.StatusCreated {
		t.Fatalf("create balance transaction status = %d, want %d; body %s", created.StatusCode(), http.StatusCreated, created.Body)
	}
	if state == balanceStateCancelled {
		cancelled, cancelErr := client.REST().CancelTransactionWithResponse(context.Background(), created.JSON201.TransactionId)
		if cancelErr != nil {
			t.Fatalf("cancel balance transaction request: %v", cancelErr)
		}
		if cancelled.StatusCode() != http.StatusOK {
			t.Fatalf("cancel balance transaction status = %d, want %d; body %s", cancelled.StatusCode(), http.StatusOK, cancelled.Body)
		}
	}

	return created
}

func createCreditLimitHistory(
	t *testing.T,
	client *apptest.Client,
	accountID int64,
	creditLimit string,
	effectiveDate string,
) *httpclient.CreateCreditLimitHistoryResponse {
	t.Helper()

	created, err := client.REST().CreateCreditLimitHistoryWithResponse(context.Background(), accountID, httpclient.CreateCreditLimitHistoryRequest{
		CreditLimit:   creditLimit,
		EffectiveDate: apptest.Date(effectiveDate),
	})
	if err != nil {
		t.Fatalf("create credit limit history request: %v", err)
	}
	if created.StatusCode() != http.StatusCreated {
		t.Fatalf("create credit limit history status = %d, want %d; body %s", created.StatusCode(), http.StatusCreated, created.Body)
	}

	return created
}

func deleteCreditLimitHistory(t *testing.T, client *apptest.Client, id int64) {
	t.Helper()

	deleted, err := client.REST().DeleteCreditLimitHistoryWithResponse(context.Background(), id)
	if err != nil {
		t.Fatalf("delete credit limit history request: %v", err)
	}
	if deleted.StatusCode() != http.StatusNoContent {
		t.Fatalf("delete credit limit history status = %d, want %d; body %s", deleted.StatusCode(), http.StatusNoContent, deleted.Body)
	}
}

type wantAccountBalance struct {
	accountID        int64
	currency         string
	current          string
	creditLimit      *string
	remainingCredit  *string
	currentBase      string
	posted           string
	unconvertedCount int64
}

func assertAccountBalances(t *testing.T, balances []httpclient.AccountBalance, want []wantAccountBalance) {
	t.Helper()

	if len(balances) != len(want) {
		t.Fatalf("account balance count = %d, want %d; balances = %+v", len(balances), len(want), balances)
	}
	for index, balance := range balances {
		if balance.AccountId != want[index].accountID ||
			balance.Currency != want[index].currency ||
			balance.CurrentBalance != want[index].current ||
			!equalOptionalString(balance.CreditLimit, want[index].creditLimit) ||
			!equalOptionalString(balance.RemainingCredit, want[index].remainingCredit) ||
			balance.CurrentBalanceBase != want[index].currentBase ||
			balance.PostedBalance != want[index].posted ||
			balance.UnconvertedCount != want[index].unconvertedCount {
			t.Fatalf("account balance at %d = %+v, want %+v; balances = %+v", index, balance, want[index], balances)
		}
	}
}

func equalOptionalString(left *string, right *string) bool {
	if left == nil || right == nil {
		return left == right
	}

	return *left == *right
}
