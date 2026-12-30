package environments

import (
	"encoding/base64"
	"time"

	authcfg "github.com/primandproper/dinnerdonebetter/backend/internal/authentication/config"
	"github.com/primandproper/dinnerdonebetter/backend/internal/branding"
	"github.com/primandproper/dinnerdonebetter/backend/internal/config"
	queuescfg "github.com/primandproper/dinnerdonebetter/backend/internal/queues/config"
	authservice "github.com/primandproper/dinnerdonebetter/backend/internal/services/auth/handlers/authentication"
	dataprivacycfg "github.com/primandproper/dinnerdonebetter/backend/internal/services/dataprivacy/config"
	paymentscfg "github.com/primandproper/dinnerdonebetter/backend/internal/services/payments/config"
	"github.com/primandproper/dinnerdonebetter/backend/internal/testutils"

	oauth2database "github.com/primandproper/platform-go/v16/authentication/oauth2serverstore"
	oauth2servercfg "github.com/primandproper/platform-go/v16/authentication/oauth2serverstore/config"
	webauthncfg "github.com/primandproper/platform-go/v16/authentication/webauthnsessions/config"
	platformdataprivacycfg "github.com/primandproper/platform-go/v16/dataprivacy/config"
	"github.com/primandproper/platform-go/v16/service"
	analyticscfg "github.com/primandproper/primitives-go/v3/analytics/config"
	tokenscfg "github.com/primandproper/primitives-go/v3/authentication/tokens/config"
	platformwebauthn "github.com/primandproper/primitives-go/v3/authentication/webauthn"
	capitalismcfg "github.com/primandproper/primitives-go/v3/capitalism/config"
	circuitbreakingcfg "github.com/primandproper/primitives-go/v3/circuitbreaking/config"
	platformconfig "github.com/primandproper/primitives-go/v3/config"
	encryptioncfg "github.com/primandproper/primitives-go/v3/cryptography/encryption/config"
	databasecfg "github.com/primandproper/primitives-go/v3/database/config"
	emailcfg "github.com/primandproper/primitives-go/v3/email/config"
	"github.com/primandproper/primitives-go/v3/encoding"
	featureflagscfg "github.com/primandproper/primitives-go/v3/featureflags/config"
	msgconfig "github.com/primandproper/primitives-go/v3/messagequeue/config"
	"github.com/primandproper/primitives-go/v3/messagequeue/redis"
	notificationscfg "github.com/primandproper/primitives-go/v3/notifications/mobile/config"
	"github.com/primandproper/primitives-go/v3/observability"
	"github.com/primandproper/primitives-go/v3/observability/logging"
	loggingcfg "github.com/primandproper/primitives-go/v3/observability/logging/config"
	tracingcfg "github.com/primandproper/primitives-go/v3/observability/tracing/config"
	"github.com/primandproper/primitives-go/v3/pointer"
	ratelimitingcfg "github.com/primandproper/primitives-go/v3/ratelimiting/config"
	"github.com/primandproper/primitives-go/v3/routing/backends/chi"
	routingcfg "github.com/primandproper/primitives-go/v3/routing/config"
	textsearchcfg "github.com/primandproper/primitives-go/v3/search/text/config"
	"github.com/primandproper/primitives-go/v3/server/grpc"
	"github.com/primandproper/primitives-go/v3/server/http"
	uploadscfg "github.com/primandproper/primitives-go/v3/uploads/config"
	"github.com/primandproper/primitives-go/v3/uploads/objectstorage"
)

// BuildIntegrationTestsConfig returns the configuration the integration test environment runs with.
func BuildIntegrationTestsConfig() *config.APIServiceConfig {
	uploadsConfig := uploadscfg.Config{
		Debug: false,
		Storage: objectstorage.Config{
			Provider:   "memory",
			BucketName: "avatars",
		},
	}

	return &config.APIServiceConfig{
		Service: service.Config{
			Name:       otelServiceName,
			HTTPClient: defaultHTTPClientConfig(),
			Encoding: &encoding.Config{
				ContentType: contentTypeJSON,
			},
			MessageQueue: &msgconfig.Config{
				Consumer: msgconfig.MessageQueueConfig{
					Provider: msgconfig.ProviderRedis,
					Redis: redis.Config{
						QueueAddresses: []string{dockerComposeWorkerQueueAddress},
					},
				},
				Publisher: msgconfig.MessageQueueConfig{
					Provider: msgconfig.ProviderRedis,
					Redis: redis.Config{
						QueueAddresses: []string{dockerComposeWorkerQueueAddress},
					},
				},
			},
			Observability: observability.Config{
				Logging: loggingcfg.Config{
					ServiceName: otelServiceName,
					Level:       logging.InfoLevel,
					Provider:    loggingcfg.ProviderSlog,
				},
				Tracing: tracingcfg.Config{
					Provider:                  "", // noop tracer for integration tests (no tracing-server required)
					SpanCollectionProbability: pointer.To(float64(0.0)),
					ServiceName:               otelServiceName,
				},
			},
			GRPCServer: &grpc.Config{
				Port: defaultGRPCPort,
			},
			FeatureFlags: &featureflagscfg.Config{
				// we're using a noop version of this in dev right now, but it still tries to instantiate a circuit breaker.
				Provider: featureflagscfg.ProviderNoop,
				CircuitBreaker: circuitbreakingcfg.Config{
					Name:                   featureFlaggerSource,
					ErrorRate:              .5,
					MinimumSampleThreshold: 100,
				},
			},
			Database: &databasecfg.Config{
				Provider:        databasecfg.ProviderPostgres,
				RunMigrations:   true,
				LogQueries:      true,
				MaxPingAttempts: maxAttempts,
				PingWaitPeriod:  platformconfig.Duration(1500 * time.Millisecond),
				MaxIdleConns:    pointer.To[uint16](5),
				MaxOpenConns:    pointer.To[uint16](7),
				ConnMaxLifetime: pointer.To(platformconfig.Duration(30 * time.Minute)),
				ReadConnection:  localdevPostgresDBConnectionDetails,
				WriteConnection: localdevPostgresDBConnectionDetails,
			},
			HTTPServer: &http.Config{
				Port:            defaultHTTPPort,
				StartupDeadline: platformconfig.Duration(time.Minute),
			},
		},
		Webhooks:     buildWebhooksConfig(),
		Metering:     config.DefaultMeteringConfig(),
		Entitlements: config.DefaultEntitlementsConfig(),
		Operations:   config.DefaultOperationsConfig(),
		Links:        config.DefaultLinksConfig(branding.LocalDevConsumerWebAppURL),
		Routing: routingcfg.Config{
			Provider: routingcfg.ProviderChi,
			Chi: &chi.Config{
				ServiceName:            otelServiceName,
				EnableCORSForLocalhost: true,
				SilenceRouteLogging:    false,
			},
		},
		Meta: config.MetaSettings{
			Debug:   false,
			RunMode: testingEnv,
		},
		Queues: queuescfg.Config{
			DataChangesTopicName:         dataChangesTopicName,
			OutboundEmailsTopicName:      outboundEmailsTopicName,
			MobileNotificationsTopicName: mobileNotificationsTopicName,
			QueuedMailTopicName:          queuedMailTopicName,
		},
		TextSearch: textsearchcfg.Config{
			// we're using a noop version of this in dev right now, but it still tries to instantiate a circuit breaker.
			Provider: textsearchcfg.ProviderNoop,
			CircuitBreaker: circuitbreakingcfg.Config{
				Name:                   featureFlaggerSource,
				ErrorRate:              .5,
				MinimumSampleThreshold: 100,
			},
		},
		Email: emailcfg.Config{
			// Nothing sends mail in this environment; v9 makes that say so rather than assume it.
			Provider: emailcfg.ProviderNoop,
		},
		Analytics: analyticscfg.Config{
			SourceConfig: analyticscfg.SourceConfig{
				// Analytics are off here, which the provider now says rather than
				// leaving it to an unset value. The circuit breaker is still built.
				Provider: analyticscfg.ProviderNoop,
				CircuitBreaker: circuitbreakingcfg.Config{
					Name:                   featureFlaggerSource,
					ErrorRate:              .5,
					MinimumSampleThreshold: 100,
				},
			},
		},
		// The suite runs a real passkey ceremony against a virtual authenticator, so the
		// relying party has to be named here: the authenticator signs for this RPID and
		// claims this origin, and either one disagreeing is a ceremony that fails
		// verification. The store is the table, which is what the suite is checking.
		Auth: authcfg.Config{
			Passkey: webauthncfg.Config{
				Provider: webauthncfg.ProviderDatabase,
				RelyingParty: platformwebauthn.Config{
					RPID:            branding.LocalDevRPID,
					RPDisplayName:   branding.CompanyName,
					RPOrigins:       branding.LocalDevWebAppOrigins(),
					CeremonyTimeout: platformconfig.Duration(passkeyCeremonyTimeout),
				},
			},
		},
		Services: config.ServicesConfig{
			// Both payment providers are named rather than left empty — the web checkout's
			// through platform-go's own config, the mobile store's through ours — because an
			// unset provider is an error precisely so that "we forgot to configure billing"
			// cannot masquerade as "we chose not to bill".
			Payments: paymentscfg.Config{
				Capitalism: capitalismcfg.Config{
					Provider: capitalismcfg.NoopProvider,
				},
				MobileProvider: capitalismcfg.NoopProvider,
			},
			Auth: authservice.Config{
				OAuth2: oauth2servercfg.Config{
					Provider: oauth2servercfg.ProviderDatabase,
					// The table prefix has to be the one migration 33 created the tables
					// under: a prefix that differs between the DDL and the store is a
					// server that comes up clean and cannot find a table.
					Database: oauth2database.Config{TablePrefix: branding.TablePrefix},
					Issuer:   localAPIPublicURL,
					// The audience every access token carries, and the identifier the gRPC
					// interceptor checks a presented token against. Named explicitly rather
					// than defaulted so that a token minted for the MCP server — which
					// shares this database, and therefore this store — is not spendable
					// here.
					Resources: []string{localAPIPublicURL},
					// Meant as "no sweeper of its own": `ddb job db-cleaner` calls Sweep
					// instead, one pass for the fleet rather than one per replica, each
					// running the same full-table delete on its own timer.
					//
					// Explicitly none, because the db-cleaner job sweeps for the fleet. v14
					// made this a *time.Duration, so an explicit zero now means "no sweeper"
					// instead of being rewritten to the ten-minute default — platform-go#456.
					SweepInterval: pointer.To(platformconfig.Duration(time.Duration(0))),
				},
				// Generous, because the suite signs in hundreds of users from one address as
				// fast as it can. The throttle itself is covered by its unit tests.
				RateLimiting: ratelimitingcfg.Config{
					Name:           authRateLimiterName,
					Provider:       ratelimitingcfg.ProviderMemory,
					RequestsPerSec: 10000,
					BurstSize:      10000,
				},
				Debug: false,
				Tokens: authcfg.TokensConfig{
					Config: tokenscfg.Config{
						Provider:     tokenscfg.ProviderPASETO,
						Issuer:       serviceName,
						Audience:     "https://api.dinnerdonebetter.dev",
						CurrentKeyID: tokenKeyID,
					},
					SigningKey: platformconfig.Secret(base64.URLEncoding.EncodeToString([]byte(testutils.Example32ByteKey))),
				},
			},
			DataPrivacy: dataprivacycfg.Config{
				ArtifactEncryptionKey: localDisclosureArtifactEncryptionKey,
				Platform: platformdataprivacycfg.Config{
					Artifacts: &platformdataprivacycfg.ArtifactsConfig{
						Storage: &objectstorage.Config{
							FilesystemConfig: &objectstorage.FilesystemConfig{RootDirectory: "/tmp"},
							BucketName:       "userdata",
							Provider:         objectstorage.FilesystemProvider,
						},
						Encryption: &encryptioncfg.Config{Provider: encryptioncfg.ProviderAES, CurrentKeyID: "v1"},
					},
				},
			},
			UploadedMedia: uploadsConfig,
		},
		PushNotifications: notificationscfg.Config{
			Provider: notificationscfg.ProviderNoop,
		},
	}
}
