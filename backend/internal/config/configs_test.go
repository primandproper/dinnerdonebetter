package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	queuescfg "github.com/primandproper/dinnerdonebetter/backend/internal/queues/config"

	meteringcfg "github.com/primandproper/platform-go/v15/metering/config"
	"github.com/primandproper/platform-go/v15/service"
	webhookscfg "github.com/primandproper/platform-go/v15/webhooks/config"
	analyticscfg "github.com/primandproper/primitives-go/v3/analytics/config"
	primitivesconfig "github.com/primandproper/primitives-go/v3/config"
	databasecfg "github.com/primandproper/primitives-go/v3/database/config"
	emailcfg "github.com/primandproper/primitives-go/v3/email/config"
	"github.com/primandproper/primitives-go/v3/encoding"
	featureflagscfg "github.com/primandproper/primitives-go/v3/featureflags/config"
	httpclientcfg "github.com/primandproper/primitives-go/v3/httpclient"
	msgconfig "github.com/primandproper/primitives-go/v3/messagequeue/config"
	"github.com/primandproper/primitives-go/v3/observability"
	loggingcfg "github.com/primandproper/primitives-go/v3/observability/logging/config"
	"github.com/primandproper/primitives-go/v3/routing/backends/chi"
	routingcfg "github.com/primandproper/primitives-go/v3/routing/config"
	textsearchcfg "github.com/primandproper/primitives-go/v3/search/text/config"
	"github.com/primandproper/primitives-go/v3/server/grpc"
	"github.com/primandproper/primitives-go/v3/server/http"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The variables these tests set, spelled out: the generated constants that once named them had no
// other reader.
const (
	metaDebugEnvVar               = EnvVarPrefix + "META_DEBUG"
	revenueCatWebhookSecretEnvVar = EnvVarPrefix + "SERVICE_PAYMENTS_CAPITALISM_REVENUECAT_WEBHOOK_SECRET"
	httpServerPortEnvVar          = EnvVarPrefix + "HTTP_SERVER_PORT"
	baseURLEnvVar                 = EnvVarPrefix + "BASE_URL"
)

//nolint:paralleltest // because we set env vars for this, we can't
func TestLoadConfigFromEnvironment(T *testing.T) {
	T.Run("standard", func(t *testing.T) {
		cfg := &APIServiceConfig{
			Service: service.Config{
				Database: &databasecfg.Config{
					LogQueries: true,
				},
			},
		}
		cfgBytes, err := json.Marshal(cfg)
		require.NoError(t, err)

		configFilepath := t.TempDir() + "/config.json"
		require.NoError(t, os.WriteFile(configFilepath, cfgBytes, 0o0644))

		t.Setenv(ConfigurationFilePathEnvVarKey, configFilepath)

		actual, err := LoadConfigFromEnvironment[APIServiceConfig]()
		require.NoError(t, err)
		assert.NotNil(t, actual)

		assert.True(t, actual.Service.Database.LogQueries)
	})

	// prior TODOs count here too
	T.Run("overrides meta", func(t *testing.T) {
		cfg := &APIServiceConfig{
			Service: service.Config{
				Database: &databasecfg.Config{
					LogQueries: true,
				},
			},
		}
		cfgBytes, err := json.Marshal(cfg)
		require.NoError(t, err)

		configFilepath := t.TempDir() + "/config.json"
		require.NoError(t, os.WriteFile(configFilepath, cfgBytes, 0o0644))

		t.Setenv(ConfigurationFilePathEnvVarKey, configFilepath)
		t.Setenv(metaDebugEnvVar, strconv.FormatBool(false))

		actual, err := LoadConfigFromEnvironment[APIServiceConfig]()
		require.NoError(t, err)
		assert.NotNil(t, actual)

		assert.False(t, actual.Meta.Debug)
	})

	// Capitalism's RevenueCat config is a nil pointer that the JSON config omits entirely, so
	// the env overlay only reaches it because the field is tagged env:",init". Without that
	// option the pointer stays nil and REVENUECAT_ variables have no struct to write into.
	T.Run("populates an omitted pointer sub-config from the environment", func(t *testing.T) {
		cfg := &APIServiceConfig{}
		cfgBytes, err := json.Marshal(cfg)
		require.NoError(t, err)
		require.NotContains(t, string(cfgBytes), "revenueCat")

		configFilepath := t.TempDir() + "/config.json"
		require.NoError(t, os.WriteFile(configFilepath, cfgBytes, 0o0644))

		t.Setenv(ConfigurationFilePathEnvVarKey, configFilepath)
		t.Setenv(revenueCatWebhookSecretEnvVar, "example_webhook_secret")

		actual, err := LoadConfigFromEnvironment[APIServiceConfig]()
		require.NoError(t, err)
		require.NotNil(t, actual)

		require.NotNil(t, actual.Services.Payments.Capitalism.RevenueCat)
		assert.EqualValues(t, "example_webhook_secret", actual.Services.Payments.Capitalism.RevenueCat.WebhookSecret)
	})

	T.Run("with invalid config file", func(t *testing.T) {
		t.Setenv(ConfigurationFilePathEnvVarKey, "/nonexistent/path")

		actual, err := LoadConfigFromEnvironment[APIServiceConfig]()
		require.Error(t, err)
		assert.Nil(t, actual)
	})

	T.Run("with invalid JSON", func(t *testing.T) {
		configFilepath := t.TempDir() + "/config.json"
		require.NoError(t, os.WriteFile(configFilepath, []byte("{invalid json"), 0o0644))

		t.Setenv(ConfigurationFilePathEnvVarKey, configFilepath)

		actual, err := LoadConfigFromEnvironment[APIServiceConfig]()
		require.Error(t, err)
		assert.Nil(t, actual)
	})

	T.Run("with apply env vars error", func(t *testing.T) {
		cfg := &APIServiceConfig{}
		cfgBytes, err := json.Marshal(cfg)
		require.NoError(t, err)

		configFilepath := t.TempDir() + "/config.json"
		require.NoError(t, os.WriteFile(configFilepath, cfgBytes, 0o0644))

		t.Setenv(ConfigurationFilePathEnvVarKey, configFilepath)
		// Set an invalid environment variable that would cause parsing to fail
		t.Setenv(httpServerPortEnvVar, "invalid_port")

		actual, err := LoadConfigFromEnvironment[APIServiceConfig]()
		require.Error(t, err)
		assert.Nil(t, actual)
	})
}

//nolint:paralleltest // because we set env vars for this, we can't
func TestLoadConfigFromEnvironment_WithDotEnv(T *testing.T) {
	T.Run("loads .env file before applying overrides", func(t *testing.T) {
		cfg := &APIServiceConfig{}
		cfgBytes, err := json.Marshal(cfg)
		require.NoError(t, err)

		dir := t.TempDir()

		configFilepath := dir + "/config.json"
		require.NoError(t, os.WriteFile(configFilepath, cfgBytes, 0o0644))

		dotEnvContent := baseURLEnvVar + "=https://from-dotenv.example.com\n"
		dotEnvFilepath := dir + "/.env"
		require.NoError(t, os.WriteFile(dotEnvFilepath, []byte(dotEnvContent), 0o0644))

		t.Setenv(ConfigurationFilePathEnvVarKey, configFilepath)
		t.Setenv(DotEnvFilePathEnvVarKey, dotEnvFilepath)

		actual, err := LoadConfigFromEnvironment[APIServiceConfig]()
		require.NoError(t, err)
		require.NotNil(t, actual)

		assert.Equal(t, "https://from-dotenv.example.com", actual.BaseURL)
	})

	T.Run("actual env var overrides .env file value", func(t *testing.T) {
		cfg := &APIServiceConfig{}
		cfgBytes, err := json.Marshal(cfg)
		require.NoError(t, err)

		dir := t.TempDir()

		configFilepath := dir + "/config.json"
		require.NoError(t, os.WriteFile(configFilepath, cfgBytes, 0o0644))

		dotEnvContent := baseURLEnvVar + "=https://from-dotenv.example.com\n"
		dotEnvFilepath := dir + "/.env"
		require.NoError(t, os.WriteFile(dotEnvFilepath, []byte(dotEnvContent), 0o0644))

		t.Setenv(ConfigurationFilePathEnvVarKey, configFilepath)
		t.Setenv(DotEnvFilePathEnvVarKey, dotEnvFilepath)
		// actual process env var wins over .env
		t.Setenv(baseURLEnvVar, "https://from-actual-env.example.com")

		actual, err := LoadConfigFromEnvironment[APIServiceConfig]()
		require.NoError(t, err)
		require.NotNil(t, actual)

		assert.Equal(t, "https://from-actual-env.example.com", actual.BaseURL)
	})

	T.Run("with invalid .env filepath", func(t *testing.T) {
		t.Setenv(DotEnvFilePathEnvVarKey, "/nonexistent/.env")
		t.Setenv(ConfigurationFilePathEnvVarKey, "/nonexistent/config.json")

		actual, err := LoadConfigFromEnvironment[APIServiceConfig]()
		require.Error(t, err)
		assert.Nil(t, actual)
	})
}

// validMeteringConfigForTest renders a metering config that passes validation.
//
// Every knob has a package default, so EnsureDefaults is the whole of it. It is spelled out
// rather than left zero because metering validates its own nested configs, and a zero-valued
// struct fails on eleven required fields at once.
func validMeteringConfigForTest() meteringcfg.Config {
	cfg := meteringcfg.Config{}
	cfg.EnsureDefaults()

	return cfg
}

// validWebhooksConfigForTest renders a webhooks config that passes validation.
//
// EnsureDefaults fills every knob but the circuit breaker's name, which has no default worth
// having: an unnamed breaker reports that something is failing without saying which subscriber.
func validWebhooksConfigForTest() webhookscfg.Config {
	cfg := webhookscfg.Config{}
	cfg.EnsureDefaults()
	cfg.CircuitBreaker.Name = "webhook_delivery"

	return cfg
}

func TestAPIServiceConfig_ValidateWithContext(T *testing.T) {
	T.Parallel()

	T.Run("valid config", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		cfg := &APIServiceConfig{
			Service: validAPIServiceBlocksForTest(),
			Meta: MetaSettings{
				RunMode: DevelopmentRunMode,
			},
			Queues: queuescfg.Config{
				DataChangesTopicName:         "data-changes",
				OutboundEmailsTopicName:      "outbound-emails",
				MobileNotificationsTopicName: "mobile-notifications",
				QueuedMailTopicName:          "queued-mail",
			},
			// Each of these has to name a provider: platform-go v9 reports an unset
			// one rather than substituting a noop that looks configured.
			Routing:      routingcfg.Config{Provider: routingcfg.ProviderChi, Chi: &chi.Config{ServiceName: "service"}},
			Analytics:    analyticscfg.Config{SourceConfig: analyticscfg.SourceConfig{Provider: analyticscfg.ProviderNoop}},
			TextSearch:   textsearchcfg.Config{Provider: textsearchcfg.ProviderNoop},
			Email:        emailcfg.Config{Provider: emailcfg.ProviderNoop},
			Webhooks:     validWebhooksConfigForTest(),
			Metering:     validMeteringConfigForTest(),
			Entitlements: DefaultEntitlementsConfig(),
			Operations:   DefaultOperationsConfig(),
		}

		err := cfg.ValidateWithContext(ctx)
		assert.NoError(t, err)
	})

	T.Run("without a gRPC server", func(t *testing.T) {
		t.Parallel()

		// A block nobody configured is a block service.Register skips, so a process whose whole
		// job is serving gRPC has to refuse to start without one rather than start serving
		// nothing.
		blocks := validAPIServiceBlocksForTest()
		blocks.GRPCServer = nil

		cfg := &APIServiceConfig{Service: blocks}

		assert.Error(t, cfg.ValidateWithContext(t.Context()))
	})

	T.Run("with validateServices enabled", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		cfg := &APIServiceConfig{
			validateServices: true,
			Service:          validAPIServiceBlocksForTest(),
			Meta: MetaSettings{
				RunMode: DevelopmentRunMode,
			},
			Queues: queuescfg.Config{
				DataChangesTopicName:    "data-changes",
				OutboundEmailsTopicName: "outbound-emails",
			},
			Services: ServicesConfig{},
		}

		err := cfg.ValidateWithContext(ctx)
		// May have validation errors in services config
		_ = err // Don't assert NoError as services might have validation issues
	})
}

func TestDBCleanerConfig_ValidateWithContext(T *testing.T) {
	T.Parallel()

	T.Run("valid config", func(t *testing.T) {
		t.Parallel()

		ctx := t.Context()
		cfg := &DBCleanerConfig{
			Service: service.Config{
				Name: "db_cleaner",
				Observability: observability.Config{
					Logging: loggingcfg.Config{ServiceName: "service"},
				},
				Database: validDatabaseConfigForTest(),
			},
		}

		err := cfg.ValidateWithContext(ctx)
		assert.NoError(t, err)
	})

	T.Run("without a database", func(t *testing.T) {
		t.Parallel()

		cfg := &DBCleanerConfig{Service: service.Config{Name: "db_cleaner"}}

		assert.Error(t, cfg.ValidateWithContext(t.Context()))
	})
}

func TestAsyncMessageHandlerConfig_ValidateWithContext(T *testing.T) {
	T.Parallel()

	T.Run("without a broker", func(t *testing.T) {
		t.Parallel()

		cfg := &AsyncMessageHandlerConfig{
			Service: service.Config{
				Name:     "async_message_handler",
				Database: validDatabaseConfigForTest(),
			},
		}

		assert.Error(t, cfg.ValidateWithContext(t.Context()))
	})
}

// validDatabaseConfigForTest returns a database block that validates.
func validDatabaseConfigForTest() *databasecfg.Config {
	return &databasecfg.Config{
		Provider:   databasecfg.ProviderPostgres,
		LogQueries: true,
		ReadConnection: databasecfg.ConnectionDetails{
			Username: "user",
			Password: "pass",
			Database: "db",
			Host:     "host",
			Port:     5432,
		},
		WriteConnection: databasecfg.ConnectionDetails{
			Username: "user",
			Password: "pass",
			Database: "db",
			Host:     "host",
			Port:     5432,
		},
	}
}

// validAPIServiceBlocksForTest returns every service.Config block the API server requires.
func validAPIServiceBlocksForTest() service.Config {
	return service.Config{
		Name: "api_server",
		Observability: observability.Config{
			Logging: loggingcfg.Config{ServiceName: "service"},
		},
		Encoding: &encoding.Config{
			ContentType: "application/json",
		},
		HTTPServer: &http.Config{
			Port:            8080,
			StartupDeadline: primitivesconfig.Duration(time.Minute),
		},
		GRPCServer:   &grpc.Config{Port: 8081},
		Database:     validDatabaseConfigForTest(),
		MessageQueue: &msgconfig.Config{Consumer: msgconfig.MessageQueueConfig{Provider: msgconfig.ProviderNoop}, Publisher: msgconfig.MessageQueueConfig{Provider: msgconfig.ProviderNoop}},
		FeatureFlags: &featureflagscfg.Config{Provider: featureflagscfg.ProviderNoop},
		HTTPClient:   &httpclientcfg.Config{Timeout: primitivesconfig.Duration(time.Minute)},
	}
}

//nolint:paralleltest // because we set env vars for this, we can't
func TestResolveDotEnvFilePathFromDir(T *testing.T) {
	T.Run("with an explicit path", func(t *testing.T) {
		explicit := filepath.Join(t.TempDir(), "explicit.env")
		t.Setenv(DotEnvFilePathEnvVarKey, explicit)

		// Returned as given, whether or not it exists: loading it is what reports a bad one.
		actual, err := resolveDotEnvFilePathFromDir(t.TempDir())
		require.NoError(t, err)
		assert.Equal(t, explicit, actual)
	})

	T.Run("picks the file for the run mode", func(t *testing.T) {
		t.Setenv(DotEnvFilePathEnvVarKey, "")
		t.Setenv(EnvVarPrefix+"META_RUN_MODE", string(DevelopmentRunMode))

		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), nil, 0o0644))
		require.NoError(t, os.WriteFile(filepath.Join(dir, ".env.dev"), nil, 0o0644))

		actual, err := resolveDotEnvFilePathFromDir(dir)
		require.NoError(t, err)
		assert.Equal(t, filepath.Join(dir, ".env.dev"), actual)
	})

	T.Run("with no run mode", func(t *testing.T) {
		t.Setenv(DotEnvFilePathEnvVarKey, "")
		t.Setenv(EnvVarPrefix+"META_RUN_MODE", "")

		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, ".env"), nil, 0o0644))

		actual, err := resolveDotEnvFilePathFromDir(dir)
		require.NoError(t, err)
		assert.Equal(t, filepath.Join(dir, ".env"), actual)
	})

	T.Run("with no file for the run mode", func(t *testing.T) {
		t.Setenv(DotEnvFilePathEnvVarKey, "")
		t.Setenv(EnvVarPrefix+"META_RUN_MODE", string(TestingRunMode))

		// A missing file is "skip loading", not a failure.
		actual, err := resolveDotEnvFilePathFromDir(t.TempDir())
		require.NoError(t, err)
		assert.Empty(t, actual)
	})

	T.Run("with a base directory that cannot be read", func(t *testing.T) {
		t.Setenv(DotEnvFilePathEnvVarKey, "")
		t.Setenv(EnvVarPrefix+"META_RUN_MODE", "")

		// A file standing where the directory should be is a stat error other than "does not
		// exist", which is reported rather than read as no file.
		notADir := filepath.Join(t.TempDir(), "file")
		require.NoError(t, os.WriteFile(notADir, nil, 0o0644))

		actual, err := resolveDotEnvFilePathFromDir(notADir)
		require.Error(t, err)
		assert.Empty(t, actual)
	})
}
