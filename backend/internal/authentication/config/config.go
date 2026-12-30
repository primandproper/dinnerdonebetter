package authcfg

import (
	"context"
	"encoding/base64"

	webauthncfg "github.com/primandproper/platform-go/v16/authentication/webauthnsessions/config"
	"github.com/primandproper/primitives-go/v3/authentication/tokens"
	tokenscfg "github.com/primandproper/primitives-go/v3/authentication/tokens/config"
	platformconfig "github.com/primandproper/primitives-go/v3/config"
	platformerrors "github.com/primandproper/primitives-go/v3/errors"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type (
	// TokensConfig is the platform's token issuer configuration.
	//
	// The issuer signs every token this application hands out — SignInService's sign-ins and
	// the tokens the OAuth2 authorization server's login hands to it. How long one lives is
	// the sign-in service's to say, not the issuer's; see internal/authentication.
	TokensConfig struct {
		tokenscfg.Config

		// SigningKey is the 32 bytes tokens are minted and read under, base64 in the URL
		// alphabet, filed under Config's CurrentKeyID. platform builds the issuer over a
		// tokens.Keyset the container supplies rather than from configuration, so this is where
		// the one key this deployment has comes from.
		SigningKey platformconfig.Secret `env:"SIGNING_KEY" json:"base64EncodedSigningKey,omitzero"`
	}

	// Config is our configuration.
	Config struct {
		_ struct{} `json:"-"`

		Tokens TokensConfig `envPrefix:"TOKENS_" json:"tokens,omitzero"`

		// Passkey is the WebAuthn relying party and the ceremony store beneath it. Both
		// halves are the platform's, which is what collapses the three timeouts this
		// application used to keep separately — the row's TTL, the timeout asked of the
		// browser, and the deadline the library enforces — into RelyingParty.CeremonyTimeout.
		//
		// Its Provider defaults to the database rather than to memory. A ceremony spans two
		// requests and nothing pins them to a replica, so a per-process store fails a
		// fraction of passkey logins in a way that reads as a browser bug.
		Passkey webauthncfg.Config `envPrefix:"PASSKEY_" json:"passkey,omitzero"`

		Debug bool `env:"DEBUG" json:"debug,omitempty"`
	}
)

var _ validation.ValidatableWithContext = (*Config)(nil)

// ValidateWithContext validates a Config struct.
func (cfg *Config) ValidateWithContext(ctx context.Context) error {
	return validation.ValidateStructWithContext(ctx, cfg,
		validation.Field(&cfg.Tokens, validation.Required),
		validation.Field(&cfg.Passkey, validation.By(func(any) error {
			return cfg.Passkey.ValidateWithContext(ctx)
		})),
	)
}

// Keyset is the signing key under the ID new tokens are minted with.
func (cfg *TokensConfig) Keyset() (tokens.Keyset, error) {
	if cfg.SigningKey.Reveal() == "" {
		return nil, platformerrors.New("no token signing key provided")
	}

	key, err := base64.URLEncoding.DecodeString(cfg.SigningKey.Reveal())
	if err != nil {
		return nil, platformerrors.Wrap(err, "decoding the token signing key")
	}

	return tokens.Keyset{tokens.KeyID(cfg.CurrentKeyID): key}, nil
}
