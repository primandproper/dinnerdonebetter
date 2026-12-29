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
	mealplanningcfg "github.com/primandproper/dinnerdonebetter/backend/internal/services/mealplanning/config"
	paymentscfg "github.com/primandproper/dinnerdonebetter/backend/internal/services/payments/config"
	"github.com/primandproper/dinnerdonebetter/backend/internal/testutils"

	oauth2database "github.com/primandproper/platform-go/v16/authentication/oauth2serverstore"
	oauth2servercfg "github.com/primandproper/platform-go/v16/authentication/oauth2serverstore/config"
	webauthncfg "github.com/primandproper/platform-go/v16/authentication/webauthnsessions/config"
	platformdataprivacycfg "github.com/primandproper/platform-go/v16/dataprivacy/config"
	"github.com/primandproper/platform-go/v16/service"
	analyticscfg "github.com/primandproper/primitives-go/v3/analytics/config"
	analyticsposthog "github.com/primandproper/primitives-go/v3/analytics/posthog"
	tokenscfg "github.com/primandproper/primitives-go/v3/authentication/tokens/config"
	platformwebauthn "github.com/primandproper/primitives-go/v3/authentication/webauthn"
	capitalismcfg "github.com/primandproper/primitives-go/v3/capitalism/config"
	circuitbreakingcfg "github.com/primandproper/primitives-go/v3/circuitbreaking/config"
	platformconfig "github.com/primandproper/primitives-go/v3/config"
	encryptioncfg "github.com/primandproper/primitives-go/v3/cryptography/encryption/config"
	databasecfg "github.com/primandproper/primitives-go/v3/database/config"
	emailcfg "github.com/primandproper/primitives-go/v3/email/config"
	"github.com/primandproper/primitives-go/v3/email/resend"
	"github.com/primandproper/primitives-go/v3/encoding"
	featureflagscfg "github.com/primandproper/primitives-go/v3/featureflags/config"
	"github.com/primandproper/primitives-go/v3/featureflags/posthog"
	msgconfig "github.com/primandproper/primitives-go/v3/messagequeue/config"
	"github.com/primandproper/primitives-go/v3/messagequeue/pubsub"
	"github.com/primandproper/primitives-go/v3/notifications/mobile/apns"
	notificationscfg "github.com/primandproper/primitives-go/v3/notifications/mobile/config"
	"github.com/primandproper/primitives-go/v3/notifications/mobile/fcm"
	"github.com/primandproper/primitives-go/v3/observability"
	"github.com/primandproper/primitives-go/v3/observability/logging"
	loggingcfg "github.com/primandproper/primitives-go/v3/observability/logging/config"
	logotelgrpc "github.com/primandproper/primitives-go/v3/observability/logging/otelgrpc"
	metricscfg "github.com/primandproper/primitives-go/v3/observability/metrics/config"
	"github.com/primandproper/primitives-go/v3/observability/metrics/otelgrpc"
	profilingcfg "github.com/primandproper/primitives-go/v3/observability/profiling/config"
	"github.com/primandproper/primitives-go/v3/observability/profiling/pyroscope"
	tracingcfg "github.com/primandproper/primitives-go/v3/observability/tracing/config"
	"github.com/primandproper/primitives-go/v3/observability/tracing/oteltrace"
	"github.com/primandproper/primitives-go/v3/pointer"
	ratelimitingcfg "github.com/primandproper/primitives-go/v3/ratelimiting/config"
	"github.com/primandproper/primitives-go/v3/routing/backends/chi"
	routingcfg "github.com/primandproper/primitives-go/v3/routing/config"
	"github.com/primandproper/primitives-go/v3/search/text/algolia"
	textsearchcfg "github.com/primandproper/primitives-go/v3/search/text/config"
	"github.com/primandproper/primitives-go/v3/server/grpc"
	"github.com/primandproper/primitives-go/v3/server/http"
	uploadscfg "github.com/primandproper/primitives-go/v3/uploads/config"
	"github.com/primandproper/primitives-go/v3/uploads/objectstorage"
)

const (
	prodGCPProject            = "dinner-done-better-prod"
	prodMediaBucket           = "media.dinnerdonebetter.com"
	prodUserDataBucket        = "userdata.dinnerdonebetter.com"
	prodOtelCollectorEndpoint = "otel-collector-svc.prod.svc.cluster.local:4317"
	// prodAPIPublicURL is where this API server answers. It is the OAuth2 issuer, the
	// resource an access token names, and the audience a session JWT is minted for — one
	// address under three protocol names, so it is spelled once.
	prodAPIPublicURL   = "https://http-api.dinnerdonebetter.com"
	prodTokensAudience = prodAPIPublicURL
	iosTeamID          = "K8R2Q5UWQS"
	iosBundleID        = "com.dinnerdonebetter.ios"
)

// BuildProdConfig returns the configuration the production environment runs with.
func BuildProdConfig() *config.APIServiceConfig {
	gcpMediaStorage := objectstorage.Config{
		Provider:     objectstorage.GCPCloudStorageProvider,
		BucketName:   prodMediaBucket,
		BucketPrefix: "avatars/",
	}

	gcpUserDataStorage := objectstorage.Config{
		Provider:   objectstorage.GCPCloudStorageProvider,
		BucketName: prodUserDataBucket,
	}

	pubsubConfig := msgconfig.MessageQueueConfig{
		Provider: msgconfig.ProviderPubSub,
		PubSub: pubsub.Config{
			ProjectID: prodGCPProject,
		},
	}

	prodObservabilityConfig := observability.Config{
		Logging: loggingcfg.Config{
			ServiceName: otelServiceName,
			Level:       logging.InfoLevel,
			Provider:    loggingcfg.ProviderOtelSlog,
			OtelSlog: &logotelgrpc.Config{
				CollectorEndpoint: prodOtelCollectorEndpoint,
				Insecure:          true,
				Timeout:           platformconfig.Duration(2 * time.Second),
			},
		},
		Metrics: metricscfg.Config{
			ServiceName: otelServiceName,
			Otel: &otelgrpc.Config{
				Insecure:             true,
				CollectorEndpoint:    prodOtelCollectorEndpoint,
				CollectionInterval:   platformconfig.Duration(30 * time.Second),
				EnableRuntimeMetrics: true,
				EnableHostMetrics:    true,
			},
			Provider: metricscfg.ProviderOtel,
			Enabled:  true,
		},
		Tracing: tracingcfg.Config{
			Provider:                  tracingcfg.ProviderOtel,
			ServiceName:               otelServiceName,
			SpanCollectionProbability: pointer.To(float64(1.0)),
			Otel: &oteltrace.Config{
				Insecure:          true,
				CollectorEndpoint: prodOtelCollectorEndpoint,
			},
		},
		Profiling: profilingcfg.Config{
			ServiceName: otelServiceName,
			Provider:    profilingcfg.ProviderPyroscope,
			Pyroscope: &pyroscope.Config{
				ServerAddress: "https://profiles-prod-001.grafana.net",
				UploadRate:    platformconfig.Duration(15 * time.Second),
			},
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
				Consumer:  pubsubConfig,
				Publisher: pubsubConfig,
			},
			Observability: prodObservabilityConfig,
			GRPCServer: &grpc.Config{
				Port: defaultGRPCPort,
			},
			FeatureFlags: &featureflagscfg.Config{
				Provider: featureflagscfg.ProviderPostHog,
				// Both keys are placeholders, overridden by env from the CSI secret. v10 made
				// PersonalAPIKey required, having found that the SDK refuses every flag
				// evaluation without one — so a config naming only the project key used to
				// validate clean and then fail to serve a single flag. It is a real secret this
				// deployment now has to supply.
				PostHog: &posthog.Config{ProjectAPIKey: placeholderValue, PersonalAPIKey: placeholderValue},
				CircuitBreaker: circuitbreakingcfg.Config{
					Name:                   featureFlaggerSource,
					ErrorRate:              .5,
					MinimumSampleThreshold: 100,
				},
			},
			Database: &databasecfg.Config{
				Provider:        databasecfg.ProviderPostgres,
				RunMigrations:   true,
				LogQueries:      false,
				MaxPingAttempts: maxAttempts,
				PingWaitPeriod:  platformconfig.Duration(time.Second),
				MaxIdleConns:    pointer.To[uint16](5),
				MaxOpenConns:    pointer.To[uint16](7),
				ConnMaxLifetime: pointer.To(platformconfig.Duration(30 * time.Minute)),
				ReadConnection: databasecfg.ConnectionDetails{
					Username: "api_db_user",
					Password: replaceAtDeploy, /* #nosec G101 */
					Database: serviceName,
					Host:     replaceAtDeploy,
					Port:     5432,
					SSLMode:  databasecfg.SSLModePrefer,
				},
				WriteConnection: databasecfg.ConnectionDetails{
					Username: "api_db_user",
					Password: replaceAtDeploy, /* #nosec G101 */
					Database: serviceName,
					Host:     replaceAtDeploy,
					Port:     5432,
					SSLMode:  databasecfg.SSLModePrefer,
				},
			},
			HTTPServer: &http.Config{
				Port:            defaultHTTPPort,
				StartupDeadline: platformconfig.Duration(60 * time.Second),
				AppleAppSiteAssociation: &http.AppleAppSiteAssociationConfig{
					TeamID:   appleTeamID,
					BundleID: appleBundleID,
				},
			},
		},
		Webhooks:     buildWebhooksConfig(),
		Metering:     config.DefaultMeteringConfig(),
		Entitlements: config.DefaultEntitlementsConfig(),
		Operations:   config.DefaultOperationsConfig(),
		Links:        config.DefaultLinksConfig(branding.ConsumerWebAppURL),
		Routing: routingcfg.Config{
			Provider: routingcfg.ProviderChi,
			Chi: &chi.Config{
				ServiceName:            otelServiceName,
				EnableCORSForLocalhost: false,
				SilenceRouteLogging:    false,
			},
		},
		// Off until prod has a shared record store. The interceptor needs one: with the
		// memory provider each replica keeps its own records, so a retry that lands on a
		// different pod re-executes and two concurrent requests can both claim the same
		// key. That is the failure this exists to prevent, so shipping it that way would
		// be worse than shipping nothing. Provision Redis, point Manager.Cache at it, and
		// flip Enabled.
		Idempotency: config.IdempotencyConfig{
			Enabled: false,
		},
		Queues: queuescfg.Config{
			DataChangesTopicName:         dataChangesTopicName,
			OutboundEmailsTopicName:      outboundEmailsTopicName,
			MobileNotificationsTopicName: mobileNotificationsTopicName,
			QueuedMailTopicName:          queuedMailTopicName,
		},
		Meta: config.MetaSettings{
			Debug:   false,
			RunMode: "production",
		},
		Email: emailcfg.Config{
			Provider: emailcfg.ProviderResend,
			Resend: &resend.Config{
				APIToken: placeholderValue, // overridden by env from api-service-config secret
			},
			CircuitBreaker: circuitbreakingcfg.Config{
				Name:                   "prod_emailer",
				ErrorRate:              .5,
				MinimumSampleThreshold: 100,
			},
		},
		Analytics: analyticscfg.Config{
			SourceConfig: analyticscfg.SourceConfig{
				Provider: analyticscfg.ProviderPostHog,
				Posthog:  &analyticsposthog.Config{APIKey: placeholderValue}, // overridden by env from api-service-config secret
				CircuitBreaker: circuitbreakingcfg.Config{
					Name:                   "api_analytics",
					ErrorRate:              .5,
					MinimumSampleThreshold: 100,
				},
			},
		},
		TextSearch: textsearchcfg.Config{
			Provider: textsearchcfg.AlgoliaProvider,
			Algolia: &algolia.Config{
				AppID:  placeholderValue, // overridden by env from the algolia-credentials secret
				APIKey: placeholderValue,
			},
			CircuitBreaker: circuitbreakingcfg.Config{
				Name:                   "prod_text_searcher",
				ErrorRate:              .5,
				MinimumSampleThreshold: 100,
			},
		},
		Auth: authcfg.Config{
			Passkey: webauthncfg.Config{
				// The table, named rather than left to the default. Ceremony state has to
				// outlive the replica that issued the challenge, and a passkey login that
				// lands on a second pod is the normal case here, not the edge one.
				Provider: webauthncfg.ProviderDatabase,
				RelyingParty: platformwebauthn.Config{
					// The bare effective domain, which covers every subdomain a web app is
					// served from. It is also the scope of every passkey registered under it:
					// changing it invalidates all of them, because an authenticator will not
					// answer for a domain it did not register against.
					RPID:          branding.PublicDomain,
					RPDisplayName: branding.CompanyName,
					RPOrigins:     branding.WebAppOrigins(),
					// One number, in the three places the ceremony's deadline used to be
					// configured separately: what the browser is asked for, what the library
					// enforces when the response comes back, and how long the row lives.
					CeremonyTimeout: platformconfig.Duration(passkeyCeremonyTimeout),
				},
			},
			Tokens: authcfg.TokensConfig{
				Config: tokenscfg.Config{
					Provider:     tokenscfg.ProviderPASETO,
					Issuer:       serviceName,
					Audience:     prodTokensAudience,
					CurrentKeyID: tokenKeyID,
				},
				SigningKey: platformconfig.Secret(base64.URLEncoding.EncodeToString([]byte(testutils.Example32ByteKey))),
			},
			Debug: false,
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
					// The issuer is this API server's own public address, not the web app's.
					// Every endpoint in the discovery document is derived from it, and a
					// client compares it against the "iss" on an authorization response — so
					// naming the consumer web app here, as the redirect-domain setting this
					// replaces did, would advertise four addresses nothing is listening at.
					Issuer: prodAPIPublicURL,
					// The audience every access token carries, and the identifier the gRPC
					// interceptor checks a presented token against. Named explicitly rather
					// than defaulted so that a token minted for the MCP server — which
					// shares this database, and therefore this store — is not spendable
					// here.
					Resources: []string{prodAPIPublicURL},
					// Meant as "no sweeper of its own": `ddb job db-cleaner` calls Sweep
					// instead, one pass for the fleet rather than one per replica, each
					// running the same full-table delete on its own timer.
					//
					// Explicitly none, because the db-cleaner job sweeps for the fleet. v14
					// made this a *time.Duration, so an explicit zero now means "no sweeper"
					// instead of being rewritten to the ten-minute default — platform-go#456.
					SweepInterval: pointer.To(platformconfig.Duration(time.Duration(0))),
				},
				// Per address, per door, per replica: memory rather than Redis because this
				// deployment provisions no Redis yet, so a fleet of n replicas admits n times
				// this. The address is the one Caddy stamps, which for a web app sign-in is the
				// cluster's egress — every person signing in through the web app shares it — so
				// the budget is sized for the site rather than for one browser.
				RateLimiting: ratelimitingcfg.Config{
					Name:           authRateLimiterName,
					Provider:       ratelimitingcfg.ProviderMemory,
					RequestsPerSec: 2,
					BurstSize:      20,
				},
				Debug: false,
				Tokens: authcfg.TokensConfig{
					Config: tokenscfg.Config{
						Provider:     tokenscfg.ProviderPASETO,
						Issuer:       serviceName,
						Audience:     prodTokensAudience,
						CurrentKeyID: tokenKeyID,
					},
					SigningKey: platformconfig.Secret(base64.URLEncoding.EncodeToString([]byte(testutils.Example32ByteKey))),
				},
			},
			DataPrivacy: dataprivacycfg.Config{
				// Supplied from the environment, like every other secret in this file.
				ArtifactEncryptionKey: "",
				Platform: platformdataprivacycfg.Config{
					Artifacts: &platformdataprivacycfg.ArtifactsConfig{
						Storage:    &gcpUserDataStorage,
						Encryption: &encryptioncfg.Config{Provider: encryptioncfg.ProviderAES, CurrentKeyID: "v1"},
					},
				},
			},
			UploadedMedia: uploadscfg.Config{
				Storage: gcpMediaStorage,
				Debug:   false,
			},
			// Domain: mealplanning
			MealPlanning: mealplanningcfg.Config{
				UseSearchService: true,
			},
		},
		PushNotifications: notificationscfg.Config{
			Provider: notificationscfg.ProviderAPNsFCM,
			APNs: &apns.Config{
				AuthKeyPath: "/mnt/apns/apns-auth-key.p8", // mounted from K8s secret apns-credentials
				TeamID:      iosTeamID,
				BundleID:    iosBundleID,
				Environment: apns.EnvironmentProduction,
			},
			FCM: &fcm.Config{
				// CredentialsPath empty: uses Application Default Credentials (GCP workload identity)
			},
		},
	}
}
