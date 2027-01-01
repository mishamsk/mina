package runtime

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/mishamsk/mina/internal/appconfig"
	"github.com/mishamsk/mina/internal/background"
	"github.com/mishamsk/mina/internal/httpapi"
	"github.com/mishamsk/mina/internal/mcpserver"
	backupfile "github.com/mishamsk/mina/internal/providers/backups/file"
	"github.com/mishamsk/mina/internal/providers/bankfeeds/plaid"
	"github.com/mishamsk/mina/internal/providers/exchangerates/frankfurter"
	"github.com/mishamsk/mina/internal/providers/inflation/bls"
	rotationfile "github.com/mishamsk/mina/internal/providers/keyrotation/file"
	providerconfigfile "github.com/mishamsk/mina/internal/providers/providerconfig/file"
	"github.com/mishamsk/mina/internal/services/accountingschema"
	"github.com/mishamsk/mina/internal/services/accounts"
	"github.com/mishamsk/mina/internal/services/apiaudit"
	authentication "github.com/mishamsk/mina/internal/services/authentication/online"
	"github.com/mishamsk/mina/internal/services/backups"
	"github.com/mishamsk/mina/internal/services/bankfeeds"
	"github.com/mishamsk/mina/internal/services/categories"
	"github.com/mishamsk/mina/internal/services/creditlimits"
	"github.com/mishamsk/mina/internal/services/dataaggregates"
	"github.com/mishamsk/mina/internal/services/dbvalidation"
	"github.com/mishamsk/mina/internal/services/demo"
	"github.com/mishamsk/mina/internal/services/exchangeratecache"
	"github.com/mishamsk/mina/internal/services/exchangerateloading"
	"github.com/mishamsk/mina/internal/services/exchangerates"
	"github.com/mishamsk/mina/internal/services/householdconfig"
	"github.com/mishamsk/mina/internal/services/inflation"
	"github.com/mishamsk/mina/internal/services/inflationloading"
	"github.com/mishamsk/mina/internal/services/keyrotation"
	"github.com/mishamsk/mina/internal/services/matchlinks"
	"github.com/mishamsk/mina/internal/services/members"
	"github.com/mishamsk/mina/internal/services/operationruns"
	"github.com/mishamsk/mina/internal/services/pages"
	"github.com/mishamsk/mina/internal/services/recurring"
	settingservice "github.com/mishamsk/mina/internal/services/settings"
	"github.com/mishamsk/mina/internal/services/shell"
	"github.com/mishamsk/mina/internal/services/tags"
	"github.com/mishamsk/mina/internal/services/transactions"
	"github.com/mishamsk/mina/internal/services/transactiontemplates"
	"github.com/mishamsk/mina/internal/services/values"
	"github.com/mishamsk/mina/internal/store"
	"github.com/mishamsk/mina/internal/webui"
	"github.com/mishamsk/mina/internal/x/lease"
)

// App owns one opened accounting state, app services, and composed HTTP handler.
type App struct {
	appDB             *store.AppDB
	services          appServices
	handler           http.Handler
	background        *background.Runner
	executionProfile  ExecutionProfile
	operationsMu      sync.Mutex
	operationsStarted bool
}

// AccountingSchemaDDL returns the embedded current target accounting DDL for offline process commands.
func AccountingSchemaDDL() string {
	return accountingschema.NewService().DDL()
}

type appServices struct {
	httpapi.Dependencies
	Backup                     *backups.Service
	ExchangeRateLoading        *exchangerateloading.Service
	StartupExchangeRateLoading *exchangerateloading.Service
	InflationLoading           *inflationloading.Service
	Leases                     accountingLeases
}

type accountingLeases struct {
	references     *lease.Lease
	exchangeRates  *lease.Lease
	recurringState *lease.Lease
	shell          *lease.Lease
}

// New opens the configured database, applies migrations, and wires the composed HTTP handler.
func New(ctx context.Context, cfg appconfig.Config, opts Options) (*App, error) {
	return newApp(ctx, cfg, opts, store.OpenAppDB)
}

// NewWithProcessDB applies migrations using an existing DuckDB process handle and wires the composed HTTP handler.
func NewWithProcessDB(ctx context.Context, db *sql.DB, cfg appconfig.Config, opts Options) (*App, error) {
	return newApp(ctx, cfg, opts, func(ctx context.Context, request store.AppDBOpenRequest) (*store.AppDB, error) {
		return store.OpenAppDBWithProcessDB(ctx, db, request)
	})
}

func newApp(
	ctx context.Context,
	cfg appconfig.Config,
	opts Options,
	openAppDB func(context.Context, store.AppDBOpenRequest) (*store.AppDB, error),
) (*App, error) {
	if err := opts.validateExecutionProfile(); err != nil {
		return nil, err
	}
	authenticationService, err := resolveAuthentication(cfg, opts.ExecutionProfile)
	if err != nil {
		return nil, err
	}
	cfg = resolveRuntimeDefaults(cfg)
	if err := Validate(cfg, opts.automaticOperationsEnabled()); err != nil {
		return nil, err
	}
	openRequest, err := appDBOpenRequest(cfg, opts.ExecutionProfile == ExecutionProfileLongRunning)
	if err != nil {
		return nil, err
	}
	existingFile := false
	if cfg.DatabasePath != "" {
		existingFile, err = databaseFileExists(cfg.DatabasePath)
		if err != nil {
			return nil, err
		}
		if err := prepareDatabasePath(cfg.DatabasePath); err != nil {
			return nil, err
		}
	}

	appDB, err := openAppDB(ctx, openRequest)
	if err != nil {
		return nil, err
	}

	if opts.BeforeMigrate != nil {
		state, err := inspectDatabase(ctx, appDB, existingFile)
		if err != nil {
			return nil, closeAppDBAfterError(appDB, err)
		}
		if err := opts.BeforeMigrate(ctx, state); err != nil {
			return nil, closeAppDBAfterError(appDB, err)
		}
	}
	if err := store.Migrate(ctx, appDB); err != nil {
		return nil, closeAppDBAfterError(appDB, fmt.Errorf("migrate database: %w", err))
	}
	if opts.startupValidationEnabled() {
		if err := validateStartupDatabase(ctx, cfg, appDB, opts); err != nil {
			return nil, closeAppDBAfterError(appDB, err)
		}
	}

	app, err := newWithAppDB(ctx, appDB, cfg, opts, authenticationService)
	if err != nil {
		return nil, closeAppDBAfterError(appDB, err)
	}

	return app, nil
}

// RotateDatabaseKeys preflights a batch before publishing a generated key or
// replacing any files. Each successful replacement survives a later failure.
func RotateDatabaseKeys(ctx context.Context, paths []string, newKeyEnv string, publish func(string) error, report func(string, string)) error {
	current, err := appconfig.DatabaseEncryptionKeyFromEnvironment()
	if err != nil {
		return err
	}
	if current == "" {
		return fmt.Errorf("%s is required", appconfig.DatabaseEncryptionKeyEnvironment)
	}
	var next string
	if newKeyEnv != "" {
		next = os.Getenv(newKeyEnv)
		if next == "" || next == current {
			return errors.New("the replacement key must be set, non-empty and different from the current key")
		}
	}

	generate := func() (string, error) {
		var key [32]byte
		rand.Read(key[:])
		value := hex.EncodeToString(key[:])
		return value, publish(value)
	}
	rotation := keyrotation.Service{
		Files:     &rotationfile.Provider{},
		Databases: store.RotationDatabases{CurrentKey: current, HTTPFSExtensionPath: bundledHTTPFSExtensionPath},
	}
	return rotation.Rotate(ctx, paths, next, generate, report)
}

// ValidateDatabase opens and validates the selected accounting database without writing to it.
func ValidateDatabase(ctx context.Context, cfg appconfig.Config, level dbvalidation.Level) (dbvalidation.Report, error) {
	if err := Validate(cfg, false); err != nil {
		return dbvalidation.Report{}, err
	}
	openRequest, err := appDBOpenRequest(cfg, false)
	if err != nil {
		return dbvalidation.Report{}, err
	}
	appDB, err := store.OpenAppDBReadOnly(ctx, openRequest)
	if err != nil {
		return dbvalidation.Report{}, err
	}
	defer func() {
		_ = appDB.Close()
	}()
	exists, err := store.AccountingLocationExists(ctx, appDB)
	if err != nil {
		return dbvalidation.Report{}, err
	}
	if !exists {
		return dbvalidation.Report{}, fmt.Errorf("accounting schema %q does not exist in database %s", appDB.Location().Schema(), cfg.DatabasePath)
	}

	householdConfig, err := newHouseholdConfigService(appDB, nil)
	if err != nil {
		return dbvalidation.Report{}, err
	}
	catalog := pages.NewService(store.NewPageStore(appDB), nil, systemClock{})
	return dbvalidation.NewService(
		store.NewDBValidationStore(appDB),
		store.NewTransactionStore(appDB),
		householdConfig,
		catalog, shell.NewService(householdConfig, catalog, nil, nil),
	).Validate(ctx, level)
}

// Database validation levels exposed through runtime so commands stay thin.
const (
	DatabaseValidationLevelShallow = dbvalidation.LevelShallow
	DatabaseValidationLevelFull    = dbvalidation.LevelFull
)

// IsDatabaseValidationInternalError reports whether err should map to validator exit code 2.
func IsDatabaseValidationInternalError(err error) bool {
	return dbvalidation.IsInternal(err)
}

func validateStartupDatabase(ctx context.Context, cfg appconfig.Config, appDB *store.AppDB, opts Options) error {
	if cfg.DatabasePath == "" {
		return nil
	}
	level, enabled, err := startupValidationLevel(cfg)
	if err != nil {
		return err
	}
	if !enabled {
		return nil
	}
	householdConfig, err := newHouseholdConfigService(appDB, opts.Dependencies.HouseholdConfigDefinitions)
	if err != nil {
		return err
	}
	catalog := pages.NewService(store.NewPageStore(appDB), nil, opts.clock())
	report, err := dbvalidation.NewService(
		store.NewDBValidationStore(appDB),
		store.NewTransactionStore(appDB),
		householdConfig,
		catalog, shell.NewService(householdConfig, catalog, nil, nil),
	).Validate(ctx, level)
	if err != nil {
		return err
	}
	failed := report.HasErrors()
	for i, finding := range report.Findings {
		if finding.ShellField == "" {
			continue
		}
		message := "shell " + finding.ShellField + ": unusable destination"
		if failed {
			report.Findings[i].Message = message
		} else if opts.HTTP.ErrorLog != nil {
			_, _ = fmt.Fprintln(opts.HTTP.ErrorLog, "warning:", message)
		}
	}
	if !failed {
		return nil
	}

	var buffer bytes.Buffer
	if err := report.Write(&buffer); err != nil {
		return err
	}

	return fmt.Errorf("database validation failed:\n%s", strings.TrimSpace(buffer.String()))
}

func newWithAppDB(ctx context.Context, appDB *store.AppDB, cfg appconfig.Config, opts Options, authenticationService *authentication.Service) (*App, error) {
	operationRepo, err := store.NewOperationRunRepository(ctx, appDB)
	if err != nil {
		return nil, err
	}
	services, err := newAppServices(ctx, appDB, cfg, opts, operationRepo, authenticationService)
	if err != nil {
		return nil, err
	}
	backgroundRunner, err := newAppBackgroundRunner(cfg, opts, services)
	if err != nil {
		return nil, err
	}
	trustedRESTHandler := httpapi.NewWithOptions(services.Dependencies, httpapi.Options{ErrorLog: opts.HTTP.ErrorLog, Timeout: opts.HTTP.Timeout})
	externalRESTHandler := httpapi.NewProtectedWithOptions(services.Dependencies, httpapi.Options{ErrorLog: opts.HTTP.ErrorLog, Timeout: opts.HTTP.Timeout})
	var mcpHandler http.Handler
	if opts.ExecutionProfile == ExecutionProfileLongRunning {
		mcpHandler, err = mcpserver.NewStreamableHTTP(trustedRESTHandler, mcpserver.Options{
			Version: opts.HTTP.MCPVersion,
		})
		if err != nil {
			return nil, err
		}
		mcpHandler = httpapi.ProtectMCP(authenticationService, mcpHandler)
	}
	handler := composeHTTPHandler(externalRESTHandler, mcpHandler, webui.New())
	if opts.HTTP.AccessLog != nil {
		handler = httpapi.AccessLogger(opts.HTTP.AccessLog)(handler)
	}

	app := &App{
		appDB:            appDB,
		services:         services,
		handler:          handler,
		background:       backgroundRunner,
		executionProfile: opts.ExecutionProfile,
	}
	backgroundRunner.Submit("dense exchange-rate cache rebuild", services.ExchangeRateCache.Rebuild)
	if opts.automaticOperationsEnabled() && !opts.Operations.DeferStart {
		app.StartOperations()
	}

	return app, nil
}

func newAppServices(
	ctx context.Context,
	appDB *store.AppDB,
	cfg appconfig.Config,
	opts Options,
	operationRepo operationruns.Repository,
	authenticationService *authentication.Service,
) (appServices, error) {
	leases := accountingLeases{
		references:     lease.New(lease.SharedCapable),
		exchangeRates:  lease.New(lease.ExclusiveOnly),
		recurringState: lease.New(lease.ExclusiveOnly),
		shell:          lease.New(lease.ExclusiveOnly),
	}
	services, err := newAccountingServices(appDB, cfg, opts, leases)
	if err != nil {
		return appServices{}, err
	}
	if err := services.HouseholdConfig.Initialize(ctx); err != nil {
		return appServices{}, fmt.Errorf("initialize household config: %w", err)
	}
	denseExchangeRateStore, err := store.NewDenseExchangeRateStore(ctx, appDB)
	if err != nil {
		return appServices{}, err
	}
	services.ExchangeRateCache = exchangeratecache.NewService(denseExchangeRateStore)
	settingsService, err := newSettingsService(cfg)
	if err != nil {
		return appServices{}, err
	}
	services.Settings = settingsService
	services.MatchLinks = matchlinks.NewService(matchLinkBooks(appDB, services), matchLinkBatches(appDB, cfg, opts, services), opts.clock())
	var provider bankfeeds.Provider
	var demoBanks *plaid.Demo
	if opts.Demo {
		demoBanks = plaid.NewDemo(opts.clock())
		provider = demoBanks
	} else {
		provider = plaidProvider(cfg, opts)
	}
	services.BankFeeds = bankfeeds.NewService(bankfeeds.Options{
		Provider: provider,
		// Appconfig keys a provider's settings group by the provider's id.
		Settings:   settingsService.GroupFields(plaid.Configuration.ProviderID),
		Repository: store.NewBankFeedStore(appDB),
		Accounts:   services.Accounts,
		Atomically: bankFeedBatches(appDB, cfg, opts, services),
		Recurring:  services.Recurring,
		MatchLinks: services.MatchLinks,
		Clock:      opts.clock(),
		OneShot:    opts.ExecutionProfile == ExecutionProfileOneShot,
	})
	services.Operations = operationruns.NewService(operationsConfig(cfg, services.BankFeeds), operationRepo, opts.clock())
	services.Demo = newDemoService(appDB, cfg, opts, services, demoBanks)
	services.Authentication = authenticationService

	return services, nil
}

func operationsConfig(cfg appconfig.Config, bankFeeds *bankfeeds.Service) operationruns.Config {
	return operationruns.Config{
		ExchangeRateLoading: operationruns.OperationConfig{
			Enabled:     cfg.ExchangeRates.AutomaticLoadingEnabled,
			ScheduleUTC: cfg.ExchangeRates.LoadScheduleUTC,
		},
		DatabaseBackup: operationruns.OperationConfig{
			Enabled:     cfg.Backups.File.Directory != "",
			ScheduleUTC: cfg.Backups.File.ScheduleUTC,
		},
		AuditLogCompaction: operationruns.OperationConfig{
			Enabled:     true,
			ScheduleUTC: cfg.AuditLog.CompactionScheduleUTC,
		},
		RecurringCatchUp: operationruns.RecurringCatchUpConfig{
			Enabled:       true,
			ScheduleLocal: recurringCatchUpScheduleLocal,
		},
		InflationIndex: operationruns.OperationConfig{
			Enabled:     cfg.Inflation.AutomaticLoadingEnabled,
			ScheduleUTC: cfg.Inflation.LoadScheduleUTC,
		},
		PlaidTransactionLoading: operationruns.PlaidTransactionLoadingConfig{
			Registered:  bankFeeds.HasLoading(),
			Refusal:     bankFeeds.RequireLoading(),
			ScheduleUTC: cfg.Plaid.LoadScheduleUTC,
		},
	}
}

func composeHTTPHandler(restHandler http.Handler, mcpHandler http.Handler, webUIHandler http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api" || strings.HasPrefix(r.URL.Path, "/api/") {
			restHandler.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/mcp" && mcpHandler != nil {
			mcpHandler.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/ui" || strings.HasPrefix(r.URL.Path, "/ui/") {
			target := strings.TrimPrefix(r.URL.Path, "/ui")
			target = "/" + strings.TrimLeft(target, "/")
			if r.URL.RawQuery != "" {
				target += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, target, http.StatusPermanentRedirect)
			return
		}

		webUIHandler.ServeHTTP(w, r)
	})
}

func newAccountingServices(
	appDB *store.AppDB,
	cfg appconfig.Config,
	opts Options,
	leases accountingLeases,
) (appServices, error) {
	exchangeRateStore := store.NewExchangeRateStore(appDB)
	startupProvider, err := startupExchangeRateProvider(cfg, opts)
	if err != nil {
		return appServices{}, err
	}
	exchangeRates := exchangerates.NewService(exchangeRateStore, leases.exchangeRates)
	exchangeRateLoading := exchangerateloading.NewService(
		exchangeRateStore,
		exchangeRates,
		exchangeRateProvider(cfg, opts),
		opts.clock(),
	)
	startupExchangeRateLoading := exchangerateloading.NewService(
		exchangeRateStore,
		exchangeRates,
		startupProvider,
		opts.clock(),
	)
	currencyUsageChanged := func() {
		exchangeRateLoading.InvalidateCurrencyCache()
		startupExchangeRateLoading.InvalidateCurrencyCache()
	}
	backupProvider, err := fileBackupProvider(cfg, opts)
	if err != nil {
		return appServices{}, err
	}
	backupService := backups.NewService(
		store.NewBackupSource(appDB),
		backupProvider,
		opts.clock(),
	)
	accountStore := store.NewAccountStore(appDB)
	categoryStore := store.NewCategoryStore(appDB)
	tagStore := store.NewTagStore(appDB)
	memberStore := store.NewMemberStore(appDB)
	accountService := accounts.NewService(accountStore, leases.references)
	categoryService := categories.NewService(categoryStore, leases.references)
	tagService := tags.NewService(tagStore, leases.references)
	memberService := members.NewService(memberStore, leases.references)
	transactionService := transactions.NewService(
		store.NewTransactionStore(appDB),
		accountService,
		categoryService,
		tagService,
		memberService,
		exchangeRates,
		leases.references,
		opts.clock(),
		currencyUsageChanged,
	)
	householdConfig, err := newHouseholdConfigService(appDB, opts.Dependencies.HouseholdConfigDefinitions)
	if err != nil {
		return appServices{}, err
	}
	inflationService := inflation.NewService(householdConfig, store.NewInflationIndexStore(appDB), opts.clock(), inflationSnapshot(appDB, opts))
	catalog := pages.NewService(store.NewPageStore(appDB), leases.references, opts.clock())
	transactionService.SetPageFilters(catalog)
	dataAggregateService := dataaggregates.NewService(
		store.NewDataAggregateStore(appDB),
		flowReportSnapshot(appDB, opts),
		leases.references,
		categoryService,
		tagService,
		transactionService,
		catalog,
		opts.clock(),
	)
	apiAuditService := apiaudit.NewService(store.NewAPIAuditStore(appDB))
	templateService := transactiontemplates.NewService(
		store.NewTransactionTemplateStore(appDB),
		accountService,
		categoryService,
		tagService,
		memberService,
		leases.references,
	)
	recurringService := recurring.NewService(
		store.NewRecurringStore(appDB),
		accountService,
		categoryService,
		tagService,
		memberService,
		templateService,
		exchangeRates,
		leases.references,
		leases.recurringState,
		opts.clock(),
		currencyUsageChanged,
	)
	accountService.SetTypeChangeValidator(transactionService)
	accountService.SetSearchTransactionFacts(transactionService)
	transactionService.SetRecurringDefinitions(recurringService)
	return appServices{
		Dependencies: httpapi.Dependencies{
			AccountingSchema: accountingschema.NewService(),
			HouseholdConfig:  householdConfig,
			Inflation:        inflationService,
			APIAudit:         apiAuditService,
			Health:           newHealthService(store.NewHealthStore(appDB)),
			Categories:       categoryService,
			Tags:             tagService,
			Members:          memberService,
			Accounts:         accountService,
			CreditLimits:     creditlimits.NewService(store.NewCreditLimitHistoryStore(appDB), accountService, leases.references, opts.clock()),
			ExchangeRates:    exchangeRates,
			Transactions:     transactionService,
			DataAggregates:   dataAggregateService,
			Pages:            catalog, Shell: shell.NewService(householdConfig, catalog, leases.references, leases.shell),
			Templates: templateService,
			Recurring: recurringService,
			Clock:     opts.clock(),
		},
		Backup:                     backupService,
		ExchangeRateLoading:        exchangeRateLoading,
		StartupExchangeRateLoading: startupExchangeRateLoading,
		InflationLoading:           inflationloading.NewService(inflationService, dataAggregateService, inflationProvider(cfg, opts), opts.clock()),
		Leases:                     leases,
	}, nil
}

// flowReportSnapshot gives each flow report a report store and an index reader bound to one transaction.
func flowReportSnapshot(appDB *store.AppDB, opts Options) dataaggregates.Snapshot {
	return func(ctx context.Context, fn func(context.Context, dataaggregates.SnapshotReaders) error) error {
		return appDB.WithTx(ctx, nil, func(tx *store.AppDB) error {
			index, err := transactionInflationService(tx, opts)
			if err != nil {
				return err
			}
			return fn(ctx, dataaggregates.SnapshotReaders{Reports: store.NewDataAggregateStore(tx), Inflation: index})
		})
	}
}

// inflationSnapshot binds each index read's section and observation reads to one transaction.
func inflationSnapshot(appDB *store.AppDB, opts Options) inflation.Snapshot {
	return func(ctx context.Context, fn func(context.Context, *inflation.Service) error) error {
		return appDB.WithTx(ctx, nil, func(tx *store.AppDB) error {
			index, err := transactionInflationService(tx, opts)
			if err != nil {
				return err
			}
			return fn(ctx, index)
		})
	}
}

func transactionInflationService(tx *store.AppDB, opts Options) (*inflation.Service, error) {
	householdConfig, err := newHouseholdConfigService(tx, opts.Dependencies.HouseholdConfigDefinitions)
	if err != nil {
		return nil, err
	}
	return inflation.NewService(householdConfig, store.NewInflationIndexStore(tx), opts.clock(), nil), nil
}

func newHouseholdConfigService(appDB *store.AppDB, extra []householdconfig.Definition) (*householdconfig.Service, error) {
	definitions := append(shell.Definitions(), inflation.SectionDefinition())
	definitions = append(definitions, extra...)
	return householdconfig.NewService(store.NewHouseholdConfigStore(appDB), definitions)
}

func newSettingsService(cfg appconfig.Config) (*settingservice.Service, error) {
	snapshot, err := appconfig.NewSettingsSnapshot(cfg)
	if err != nil {
		return nil, err
	}
	return settingservice.NewService(newSettingsSnapshot(snapshot)), nil
}

func fileBackupProvider(cfg appconfig.Config, opts Options) (backups.Provider, error) {
	if opts.Dependencies.BackupProvider != nil {
		return opts.Dependencies.BackupProvider, nil
	}
	if cfg.Backups.File.Directory == "" {
		return nil, nil
	}

	return backupfile.New(backupfile.Options{
		Directory:      cfg.Backups.File.Directory,
		RetentionCount: cfg.Backups.File.RetentionCount,
	})
}

func exchangeRateProvider(cfg appconfig.Config, opts Options) exchangerateloading.RateProvider {
	if opts.Dependencies.ExchangeRateProviderFactory != nil {
		return opts.Dependencies.ExchangeRateProviderFactory
	}

	return frankfurter.NewTargetedProvider(frankfurter.Options{
		BaseURL: cfg.ExchangeRates.Frankfurter.BaseURL,
		Clock:   opts.clock(),
	})
}

func inflationProvider(cfg appconfig.Config, opts Options) inflationloading.Provider {
	return bls.New(bls.Options{
		BaseURL:         cfg.Inflation.BLS.BaseURL,
		RegistrationKey: appconfig.BLSRegistrationKeyFromEnvironment(),
		HTTPClient:      opts.Dependencies.InflationHTTPClient,
	})
}

func plaidProvider(cfg appconfig.Config, opts Options) *plaid.Provider {
	return plaid.New(plaid.Options{
		ClientID:      plaid.Key{Variable: appconfig.PlaidClientIDEnvironment, Value: appconfig.PlaidClientIDFromEnvironment()},
		Secret:        plaid.Key{Variable: appconfig.PlaidSecretEnvironment, Value: appconfig.PlaidSecretFromEnvironment()},
		Environment:   cfg.Plaid.Environment,
		Configuration: providerconfigfile.NewStore(cfg.ConfigFilePath, plaid.Configuration.ProviderID),
		Clock:         opts.clock(),
		HTTPClient:    opts.Dependencies.PlaidHTTPClient,
	})
}

func startupExchangeRateProvider(cfg appconfig.Config, opts Options) (exchangerateloading.RateProvider, error) {
	if opts.Dependencies.StartupExchangeRateProviderFactory != nil {
		return opts.Dependencies.StartupExchangeRateProviderFactory, nil
	}
	if !opts.automaticOperationsEnabled() || !cfg.ExchangeRates.AutomaticLoadingEnabled {
		return exchangeRateProvider(cfg, opts), nil
	}
	if exchangeRateStartupProvider(cfg) == "frankfurter_api" {
		return exchangeRateProvider(cfg, opts), nil
	}
	path, err := frankfurter.CachePath(cfg.CacheDir)
	if err != nil {
		return nil, err
	}

	return frankfurter.NewFileProvider(frankfurter.FileOptions{Path: path}), nil
}

func demoDependencies(s appServices) demo.Services {
	return demo.Services{
		Accounts:        s.Accounts,
		Categories:      s.Categories,
		Tags:            s.Tags,
		Members:         s.Members,
		CreditLimits:    s.CreditLimits,
		ExchangeRates:   s.ExchangeRates,
		Recurring:       s.Recurring,
		Templates:       s.Templates,
		Transactions:    s.Transactions,
		HouseholdConfig: s.HouseholdConfig,
		Inflation:       s.Inflation,
	}
}

// newDemoService takes the made-up banks of a process started in demo, and nil in any other.
func newDemoService(appDB *store.AppDB, cfg appconfig.Config, opts Options, mainServices appServices, demoBanks *plaid.Demo) *demo.Service {
	var banks *demo.Banks
	if demoBanks != nil {
		banks = &demo.Banks{
			Provider: demoBanks, Load: demoBankLoad(mainServices), Feeds: mainServices.BankFeeds, MatchLinks: mainServices.MatchLinks,
			Accounts: mainServices.Accounts, Transactions: mainServices.Transactions,
		}
	}
	return demo.NewService(demo.Dependencies{
		Clock: opts.clock(),
		Banks: banks,
		Atomic: func(ctx context.Context, fn func(context.Context, demo.Services) error) error {
			return lease.Combine(ctx, []lease.Func{
				mainServices.Leases.references.WithExclusiveLease,
				mainServices.Leases.exchangeRates.WithExclusiveLease,
				mainServices.Leases.recurringState.WithExclusiveLease,
				mainServices.Leases.shell.WithExclusiveLease,
			}, func(ctx context.Context) error {
				if err := appDB.WithTx(ctx, nil, func(txAppDB *store.AppDB) error {
					txServices, err := newAccountingServices(txAppDB, cfg, opts, mainServices.Leases)
					if err != nil {
						return err
					}
					return fn(ctx, demoDependencies(txServices))
				}); err != nil {
					return err
				}
				invalidateReferenceCaches(mainServices)
				return nil
			})
		},
	})
}

// demoBankLoad runs a load as a recorded run, as the background runner does for a load that somebody may start.
func demoBankLoad(services appServices) func(context.Context) error {
	return func(ctx context.Context) error {
		run, err := services.Operations.RecordRunStart(ctx, operationruns.PlaidTransactionLoadingOperationID, operationruns.RunTriggerStartup)
		if err != nil {
			return err
		}
		if err := services.BankFeeds.Load(ctx, false, func(detail bankfeeds.LoadDetail) {
			services.Operations.RecordPlaidTransactionLoadingDetail(run.ID, detail)
		}); err != nil {
			return err
		}
		_, err = services.Operations.RecordRunSuccess(ctx, run)

		return err
	}
}

func bankFeedBatches(appDB *store.AppDB, cfg appconfig.Config, opts Options, mainServices appServices) bankfeeds.Atomically {
	return func(ctx context.Context, batch func(context.Context, bankfeeds.Books) error) error {
		return runBankLineBatch(ctx, appDB, cfg, opts, mainServices, func(ctx context.Context, txAppDB *store.AppDB, txServices appServices) error {
			return batch(ctx, bankfeeds.Books{
				Transactions: txServices.Transactions, Accounts: txServices.Accounts, Repository: store.NewBankFeedStore(txAppDB),
			})
		})
	}
}

func matchLinkBatches(appDB *store.AppDB, cfg appconfig.Config, opts Options, mainServices appServices) matchlinks.Atomically {
	return func(ctx context.Context, batch func(context.Context, matchlinks.Books) error) error {
		return runBankLineBatch(ctx, appDB, cfg, opts, mainServices, func(ctx context.Context, txAppDB *store.AppDB, txServices appServices) error {
			return batch(ctx, matchLinkBooks(txAppDB, txServices))
		})
	}
}

func matchLinkBooks(appDB *store.AppDB, services appServices) matchlinks.Books {
	return matchlinks.Books{Repository: store.NewMatchLinkStore(appDB), Transactions: services.Transactions, Recurring: services.Recurring}
}

// runBankLineBatch runs a batch over services bound to one database transaction. References cannot change meanwhile. The
// recurring-state lease lets an approval confirm an expected transaction, and it keeps batches from meeting on one bank line.
func runBankLineBatch(
	ctx context.Context,
	appDB *store.AppDB,
	cfg appconfig.Config,
	opts Options,
	mainServices appServices,
	batch func(context.Context, *store.AppDB, appServices) error,
) error {
	return lease.Combine(ctx, []lease.Func{
		mainServices.Leases.references.WithSharedLease,
		mainServices.Leases.recurringState.WithExclusiveLease,
	}, func(ctx context.Context) error {
		if err := appDB.WithTx(ctx, nil, func(txAppDB *store.AppDB) error {
			txServices, err := newAccountingServices(txAppDB, cfg, opts, mainServices.Leases)
			if err != nil {
				return err
			}
			return batch(ctx, txAppDB, txServices)
		}); err != nil {
			return err
		}
		invalidateCurrencyCaches(mainServices)
		return nil
	})
}

func invalidateReferenceCaches(services appServices) {
	services.Accounts.InvalidateReferenceCache()
	services.Categories.InvalidateReferenceCache()
	services.Tags.InvalidateReferenceCache()
	services.Members.InvalidateReferenceCache()
	invalidateCurrencyCaches(services)
}

func invalidateCurrencyCaches(services appServices) {
	services.ExchangeRateLoading.InvalidateCurrencyCache()
	services.StartupExchangeRateLoading.InvalidateCurrencyCache()
}

// AccountingLocation returns the database and schema holding accounting state.
func (a *App) AccountingLocation() store.AccountingLocation {
	return a.appDB.Location()
}

// ParseDemoAnchorDate validates an optional startup demo anchor.
func ParseDemoAnchorDate(value string) (*values.CivilDate, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := values.ParseCivilDate(value)
	if err != nil {
		return nil, fmt.Errorf("parse demo anchor date: %w", err)
	}
	if err := demo.ValidateAnchorDate(parsed); err != nil {
		return nil, err
	}
	return &parsed, nil
}

// SeedDemo seeds deterministic demo data for startup demo mode.
// Nil values use the current local civil date and default history window.
func (a *App) SeedDemo(ctx context.Context, anchorDate *values.CivilDate, maxMonths *int) (demo.Summary, error) {
	return a.services.Demo.Seed(ctx, anchorDate, maxMonths)
}

// StartOperations starts runtime-owned startup and recurring operations once.
func (a *App) StartOperations() {
	if a == nil || a.background == nil || a.executionProfile != ExecutionProfileLongRunning {
		return
	}
	a.operationsMu.Lock()
	defer a.operationsMu.Unlock()
	if a.operationsStarted {
		return
	}
	a.operationsStarted = true
	a.background.Start()
}

// Handler returns the composed HTTP handler.
func (a *App) Handler() http.Handler {
	return a.handler
}

// Close releases process resources owned by the app.
func (a *App) Close() error {
	if a.background != nil {
		a.background.Close()
	}
	if a.services.APIAudit != nil {
		a.services.APIAudit.WaitForPendingRecords()
	}
	if a.appDB == nil {
		return nil
	}

	return a.appDB.Close()
}

func newAppBackgroundRunner(cfg appconfig.Config, opts Options, services appServices) (*background.Runner, error) {
	const startupExchangeRateOperationTimeout = frankfurterInitialCacheLoadTimeout + exchangeRateLoadTimeout

	runner := background.NewRunner(services.Operations, opts.clock(), opts.Operations.ErrorLog)
	startupInvocation := background.Invocation{
		Run:     startupExchangeRateLoad(cfg, opts, services.StartupExchangeRateLoading, services.ExchangeRateCache.Rebuild, services.Transactions.BackfillMissingAmountUSD),
		Timeout: exchangeRateLoadTimeout,
	}
	if populatesFrankfurterCacheAtStartup(cfg, opts) {
		startupInvocation.Timeout = startupExchangeRateOperationTimeout
	}
	op := background.Operation{
		ID:  operationruns.ExchangeRateLoadingOperationID,
		Key: string(operationruns.ExchangeRateLoadingOperationID),
		Invocation: background.Invocation{
			Run:     exchangeRateOperationRun(services.ExchangeRateLoading.Load, services.ExchangeRateCache.Rebuild, services.Transactions.BackfillMissingAmountUSD),
			Timeout: exchangeRateLoadTimeout,
		},
		StartupInvocation: &startupInvocation,
		MaxRetries:        2,
	}
	if opts.automaticOperationsEnabled() && cfg.ExchangeRates.AutomaticLoadingEnabled {
		op.Startup = true
		op.Schedule = cfg.ExchangeRates.LoadScheduleUTC
	}
	if err := runner.Register(op); err != nil {
		return nil, err
	}

	backupOp := background.Operation{
		ID:  operationruns.DatabaseBackupOperationID,
		Key: string(operationruns.DatabaseBackupOperationID),
		Invocation: background.Invocation{
			Run:     databaseBackupOperationRun(services.Backup.Run),
			Timeout: 2 * time.Minute,
		},
		MaxRetries: 0,
	}
	if opts.automaticOperationsEnabled() && cfg.Backups.File.ScheduleUTC != "" {
		backupOp.Schedule = cfg.Backups.File.ScheduleUTC
	}
	if err := runner.Register(backupOp); err != nil {
		return nil, err
	}

	auditLogCompactionOp := background.Operation{
		ID:  operationruns.AuditLogCompactionOperationID,
		Key: string(operationruns.AuditLogCompactionOperationID),
		Invocation: background.Invocation{
			Run: func(ctx context.Context, _ background.Run) error {
				return services.APIAudit.Compact(ctx, opts.clock().Now(), cfg.AuditLog.RetentionMonths)
			},
			Timeout: 2 * time.Minute,
		},
		MaxRetries: 0,
	}
	if opts.automaticOperationsEnabled() {
		auditLogCompactionOp.Schedule = cfg.AuditLog.CompactionScheduleUTC
	}
	if err := runner.Register(auditLogCompactionOp); err != nil {
		return nil, err
	}

	recurringCatchUpOp := background.Operation{
		ID:            operationruns.RecurringCatchUpOperationID,
		Key:           string(operationruns.RecurringCatchUpOperationID),
		ScheduleLocal: true,
		Invocation: background.Invocation{
			Run: func(ctx context.Context, _ background.Run) error {
				return services.Recurring.CatchUp(ctx, values.LocalCivilDateFromTime(opts.clock().Now()))
			},
			Timeout: 2 * time.Minute,
		},
		MaxRetries: 0,
	}
	if opts.automaticOperationsEnabled() {
		recurringCatchUpOp.Schedule = recurringCatchUpScheduleLocal
		recurringCatchUpOp.Startup = true
	}
	if err := runner.Register(recurringCatchUpOp); err != nil {
		return nil, err
	}

	inflationIndexOp := background.Operation{
		ID:  operationruns.InflationIndexLoadingOperationID,
		Key: string(operationruns.InflationIndexLoadingOperationID),
		Invocation: background.Invocation{
			Run: func(ctx context.Context, _ background.Run) error {
				return classifyInflationIndexOperationError(services.InflationLoading.Load(ctx))
			},
			Timeout: inflationIndexLoadTimeout,
		},
		MaxRetries: 2,
	}
	if opts.automaticOperationsEnabled() && cfg.Inflation.AutomaticLoadingEnabled {
		inflationIndexOp.Startup = true
		inflationIndexOp.Schedule = cfg.Inflation.LoadScheduleUTC
	}
	if err := runner.Register(inflationIndexOp); err != nil {
		return nil, err
	}

	if services.BankFeeds.HasLoading() {
		plaidLoadingOp := background.Operation{
			ID:  operationruns.PlaidTransactionLoadingOperationID,
			Key: string(operationruns.PlaidTransactionLoadingOperationID),
			Invocation: background.Invocation{
				Run: func(ctx context.Context, run background.Run) error {
					return services.BankFeeds.Load(ctx, run.Input.ReadFromStart, func(detail bankfeeds.LoadDetail) {
						services.Operations.RecordPlaidTransactionLoadingDetail(run.ID, detail)
					})
				},
				Timeout: bankLoadTimeout,
			},
		}
		if opts.automaticOperationsEnabled() && services.BankFeeds.RequireLoading() == nil {
			plaidLoadingOp.Schedule = cfg.Plaid.LoadScheduleUTC
		}
		if err := runner.Register(plaidLoadingOp); err != nil {
			return nil, err
		}
	}

	services.Operations.SetTrigger(runner)

	return runner, nil
}

func startupExchangeRateLoad(
	cfg appconfig.Config,
	opts Options,
	loader *exchangerateloading.Service,
	rebuild func(context.Context) error,
	backfill func(context.Context) error,
) background.OperationFunc {
	return func(ctx context.Context, _ background.Run) error {
		if populatesFrankfurterCacheAtStartup(cfg, opts) {
			cacheCtx, cancelCache := context.WithTimeout(ctx, frankfurterInitialCacheLoadTimeout)
			err := ensureFrankfurterCache(cacheCtx, cfg, opts)
			cancelCache()
			if err != nil {
				return classifyExchangeRateOperationError(err)
			}
		}

		loadCtx, cancelLoad := context.WithTimeout(ctx, exchangeRateLoadTimeout)
		defer cancelLoad()

		return runExchangeRateLoadWithBackfill(loadCtx, loader.Load, rebuild, backfill)
	}
}

const (
	exchangeRateLoadTimeout            = 2 * time.Minute
	frankfurterInitialCacheLoadTimeout = 15 * time.Minute
	recurringCatchUpScheduleLocal      = "1 0 * * *"
	inflationIndexLoadTimeout          = 2 * time.Minute
	// bankLoadTimeout leaves time for the whole history of every bank, page by page.
	bankLoadTimeout = 30 * time.Minute
)

func populatesFrankfurterCacheAtStartup(cfg appconfig.Config, opts Options) bool {
	return opts.Dependencies.StartupExchangeRateProviderFactory == nil &&
		exchangeRateStartupProvider(cfg) == "frankfurter_file"
}

func exchangeRateOperationRun(
	run func(context.Context) error,
	rebuild func(context.Context) error,
	backfill func(context.Context) error,
) background.OperationFunc {
	return func(ctx context.Context, _ background.Run) error {
		return runExchangeRateLoadWithBackfill(ctx, run, rebuild, backfill)
	}
}

func runExchangeRateLoadWithBackfill(
	ctx context.Context,
	run func(context.Context) error,
	rebuild func(context.Context) error,
	backfill func(context.Context) error,
) error {
	loadErr := run(ctx)
	if errors.Is(loadErr, context.Canceled) || errors.Is(loadErr, context.DeadlineExceeded) {
		return classifyExchangeRateOperationError(loadErr)
	}
	var rebuildErr error
	if rebuild != nil {
		rebuildErr = rebuild(ctx)
	}
	var backfillErr error
	if backfill != nil {
		backfillErr = backfill(ctx)
	}

	return classifyExchangeRateOperationError(errors.Join(loadErr, rebuildErr, backfillErr))
}

func classifyExchangeRateOperationError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return background.Canceled(err)
	case errors.Is(err, exchangerateloading.ErrProviderUnavailable), errors.Is(err, exchangerateloading.ErrProviderTimeout):
		return background.Transient(err)
	default:
		return background.Permanent(err)
	}
}

// classifyInflationIndexOperationError retries provider outages only; a spent quota cannot succeed before it resets.
func classifyInflationIndexOperationError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return background.Canceled(err)
	case errors.Is(err, inflationloading.ErrProviderUnavailable), errors.Is(err, inflationloading.ErrProviderTimeout):
		return background.Transient(err)
	default:
		return background.Permanent(err)
	}
}

func databaseBackupOperationRun(run func(context.Context) error) background.OperationFunc {
	return func(ctx context.Context, _ background.Run) error {
		return classifyDatabaseBackupOperationError(run(ctx))
	}
}

func classifyDatabaseBackupOperationError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return background.Canceled(err)
	default:
		return background.Permanent(err)
	}
}

func ensureFrankfurterCache(ctx context.Context, cfg appconfig.Config, opts Options) error {
	path, err := frankfurter.CachePath(cfg.CacheDir)
	if err != nil {
		return err
	}
	from, to := frankfurter.DefaultHistoryWindow(opts.clock())

	return frankfurter.PopulateCache(ctx, frankfurter.CacheOptions{
		BaseURL:    cfg.ExchangeRates.Frankfurter.BaseURL,
		Path:       path,
		From:       from,
		To:         to,
		HTTPClient: opts.Dependencies.FrankfurterCacheHTTPClient,
	})
}

func exchangeRateStartupProvider(cfg appconfig.Config) string {
	if cfg.ExchangeRates.StartupProvider == "" {
		return "frankfurter_file"
	}

	return cfg.ExchangeRates.StartupProvider
}

func prepareDatabasePath(path string) error {
	_, err := os.Stat(path)
	if err == nil {
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("stat database path: %w", err)
	}

	parent := filepath.Dir(path)
	if parent == "." || parent == "" {
		return nil
	}
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return fmt.Errorf("create database parent directory: %w", err)
	}

	return nil
}

func databaseFileExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return false, fmt.Errorf("stat database path: %w", err)
	}

	return false, nil
}

func inspectDatabase(ctx context.Context, appDB *store.AppDB, existingFile bool) (DatabaseState, error) {
	schemaExists, err := store.AccountingLocationExists(ctx, appDB)
	if err != nil {
		return DatabaseState{}, err
	}
	pending, err := store.HasPendingMigrations(ctx, appDB)
	if err != nil {
		return DatabaseState{}, err
	}

	return DatabaseState{ExistingFile: existingFile, SchemaExists: schemaExists, PendingMigrations: pending}, nil
}

func closeAppDBAfterError(appDB *store.AppDB, err error) error {
	if closeErr := appDB.Close(); closeErr != nil {
		return fmt.Errorf("%w; close database: %w", err, closeErr)
	}

	return err
}
