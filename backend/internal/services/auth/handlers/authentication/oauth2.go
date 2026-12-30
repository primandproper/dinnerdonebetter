package authentication

import (
	"context"
	"fmt"
	"html/template"
	"net/http"

	"github.com/primandproper/dinnerdonebetter/backend/internal/branding"

	platformoauth2clients "github.com/primandproper/platform-go/v16/authentication/oauth2clients"
	"github.com/primandproper/platform-go/v16/authentication/oauth2clients/authserver"
	oauth2servercfg "github.com/primandproper/platform-go/v16/authentication/oauth2serverstore/config"
	"github.com/primandproper/platform-go/v16/authentication/signin"
	"github.com/primandproper/primitives-go/v3/authentication/oauth2server"
	"github.com/primandproper/primitives-go/v3/database"
	"github.com/primandproper/primitives-go/v3/observability/logging"
	"github.com/primandproper/primitives-go/v3/observability/metrics"
	"github.com/primandproper/primitives-go/v3/observability/tracing"
)

// ProvideOAuth2Server builds the API server's OAuth 2.1 authorization server.
//
// The store is the platform's protocol store with its client half redirected at the
// registry, which is authserver.NewStore. Codes, access tokens and refresh tokens are protocol
// records that nothing outside the authorization server reads. A client registration is an
// administered object with a listing endpoint, permissions, an archival lifecycle and an audit
// trail, none of which oauth2server.Store models — its client half is sized for the anonymous
// RFC 7591 registration this server does not serve.
//
// The two ways to a code are the other two halves of that package, and both put
// oauth2clients.Client.Admits on the path. authenticator is authserver.NewAuthenticator, the
// login form: signin.Service.Authenticate, so a person typing a password there meets the same
// decoy hash, status checks, second factor and failed-sign-in hook as every other door. resolver
// is authserver.NewGuardedResolver over NewSessionResolver, for a first-party client presenting a
// sign-in it already holds. The resolver is consulted first, on GET and POST alike, so a request
// carrying a live sign-in never meets the form.
func ProvideOAuth2Server(
	ctx context.Context,
	logger logging.Logger,
	tracerProvider tracing.Provider,
	metricsProvider metrics.Provider,
	cfg *oauth2servercfg.Config,
	dbClient database.Client,
	authenticator oauth2server.SubjectAuthenticator,
	resolver oauth2server.SubjectResolver,
	clients platformoauth2clients.Store,
) (*oauth2server.Server, error) {
	store, err := oauth2servercfg.NewStore(ctx, cfg, dbClient,
		oauth2servercfg.WithLogger(logger),
		oauth2servercfg.WithTracerProvider(tracerProvider),
		oauth2servercfg.WithMetricsProvider(metricsProvider),
	)
	if err != nil {
		return nil, fmt.Errorf("building oauth2 store: %w", err)
	}

	registryStore, err := authserver.NewStore(store, clients, dbClient,
		authserver.WithStoreLogger(logger),
		authserver.WithStoreTracerProvider(tracerProvider),
		authserver.WithStoreMetricsProvider(metricsProvider),
	)
	if err != nil {
		return nil, fmt.Errorf("building oauth2 client registry store: %w", err)
	}

	srv, err := oauth2server.NewServer(cfg.Issuer, registryStore, authenticator,
		oauth2server.WithLogger(logger),
		oauth2server.WithTracerProvider(tracerProvider),
		oauth2server.WithMetricsProvider(metricsProvider),
		oauth2server.WithAccessTokenTTL(cfg.AccessTokenTTL.Duration()),
		oauth2server.WithRefreshTokenTTL(cfg.RefreshTokenTTL.Duration()),
		oauth2server.WithAuthorizationCodeTTL(cfg.AuthorizationCodeTTL.Duration()),
		oauth2server.WithRefreshReuseDetection(!cfg.DisableRefreshReuseDetection),
		oauth2server.WithResources(cfg.Resources...),
		oauth2server.WithScopes(cfg.Scopes...),
		oauth2server.WithServiceDocumentation(cfg.ServiceDocumentation),
		oauth2server.WithLoginRenderer(newLoginRenderer(logger)),
		oauth2server.WithSubjectResolver(resolver),
		oauth2server.WithDynamicRegistration(false),
	)
	if err != nil {
		return nil, fmt.Errorf("building oauth2 authorization server: %w", err)
	}

	return srv, nil
}

// ProvideLoginFormAuthenticator is the login form's half of /authorize: platform's
// authserver.Authenticator, which signs the person in through signin.Service.Authenticate and then
// asks the client's registration whether it admits them.
//
// Through signin rather than beside it, so the form meets everything every other door does: the
// decoy hash for a handle that names nobody, the standing and second-factor checks after the
// password rather than before it, and the failed-sign-in hook. The form this replaced read the
// user and returned before hashing anything when the username named nobody.
func ProvideLoginFormAuthenticator(
	signIn *signin.Service,
	clients platformoauth2clients.Store,
	dbClient database.Client,
	logger logging.Logger,
	tracerProvider tracing.Provider,
	metricsProvider metrics.Provider,
) (*authserver.Authenticator, error) {
	return authserver.NewAuthenticator(signIn, clients, dbClient,
		authserver.WithLogger(logger),
		authserver.WithTracerProvider(tracerProvider),
		authserver.WithMetricsProvider(metricsProvider),
	)
}

// loginTemplateData is what the login form renders from: the platform's view of the
// authorization request, plus the one thing branding owns.
type loginTemplateData struct {
	_ struct{} `json:"-"`

	CompanyName string

	// TOTPCodeField is the field the code is posted in, which is the one the platform's
	// authenticator reads — oauth2server.FieldTOTPCode — rather than a spelling of its own.
	TOTPCodeField string

	oauth2server.LoginView
}

// loginTemplate draws the sign-in form a browser arriving without a session sees.
//
// html/template rather than concatenation, because ClientName is a registered client's name
// and a renderer that builds this by hand is choosing to be an XSS.
var loginTemplate = template.Must(template.New("login").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.CompanyName}} — Sign In</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background: #f5f5f5; display: flex; justify-content: center; align-items: center; min-height: 100vh; }
        .card { background: white; border-radius: 12px; padding: 2rem; width: 100%; max-width: 400px; box-shadow: 0 2px 8px rgba(0,0,0,0.1); }
        h1 { font-size: 1.5rem; margin-bottom: 0.5rem; text-align: center; }
        .client { font-size: 0.875rem; color: #666; text-align: center; margin-bottom: 1.5rem; }
        label { display: block; font-size: 0.875rem; font-weight: 500; margin-bottom: 0.25rem; color: #333; }
        input[type="text"], input[type="password"] { width: 100%; padding: 0.625rem; border: 1px solid #ddd; border-radius: 6px; font-size: 1rem; margin-bottom: 1rem; }
        input:focus { outline: none; border-color: #4a90d9; box-shadow: 0 0 0 2px rgba(74,144,217,0.2); }
        button { width: 100%; padding: 0.75rem; background: #4a90d9; color: white; border: none; border-radius: 6px; font-size: 1rem; font-weight: 500; cursor: pointer; }
        button:hover { background: #3a7bc8; }
        .error { background: #fee; color: #c33; padding: 0.75rem; border-radius: 6px; margin-bottom: 1rem; font-size: 0.875rem; }
        .scopes { font-size: 0.8125rem; color: #666; margin-bottom: 1rem; }
    </style>
</head>
<body>
    <div class="card">
        <h1>Sign In</h1>
        {{with .ClientName}}<p class="client">to continue to {{.}}</p>{{end}}
        {{with .Error}}<div class="error">{{.}}</div>{{end}}
        {{with .Scopes}}<p class="scopes">Requested access: {{range $i, $s := .}}{{if $i}}, {{end}}{{$s}}{{end}}</p>{{end}}
        <form method="POST" action="{{.Action}}">
            <label for="username">Username</label>
            <input type="text" id="username" name="username" required autofocus>

            <label for="password">Password</label>
            <input type="password" id="password" name="password" required>

            <label for="{{.TOTPCodeField}}">TOTP Code</label>
            <input type="text" id="{{.TOTPCodeField}}" name="{{.TOTPCodeField}}" autocomplete="one-time-code" inputmode="numeric" pattern="[0-9]*">

            <button type="submit">Sign In</button>
        </form>
    </div>
</body>
</html>`))

// newLoginRenderer draws the platform's login form in this application's brand.
func newLoginRenderer(logger logging.Logger) oauth2server.LoginRenderer {
	return oauth2server.LoginRendererFunc(func(_ context.Context, res http.ResponseWriter, view oauth2server.LoginView) {
		res.Header().Set("Content-Type", "text/html; charset=utf-8")

		if view.Error != "" {
			res.WriteHeader(http.StatusUnauthorized)
		}

		if err := loginTemplate.Execute(res, &loginTemplateData{
			LoginView:     view,
			CompanyName:   branding.CompanyName,
			TOTPCodeField: oauth2server.FieldTOTPCode,
		}); err != nil {
			logging.EnsureLogger(logger).WithValue("client_name", view.ClientName).Error("rendering login form", err)
		}
	})
}
