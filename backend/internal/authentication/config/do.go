package authcfg

import (
	"github.com/primandproper/primitives-go/v3/authentication/tokens"
	tokenscfg "github.com/primandproper/primitives-go/v3/authentication/tokens/config"

	"github.com/samber/do/v2"
)

// RegisterConfigs registers auth config sub-fields with the injector.
func RegisterConfigs(i do.Injector) {
	do.Provide[*TokensConfig](i, func(i do.Injector) (*TokensConfig, error) {
		cfg := do.MustInvoke[*Config](i)
		return &cfg.Tokens, nil
	})

	do.Provide[*tokenscfg.Config](i, func(i do.Injector) (*tokenscfg.Config, error) {
		return &do.MustInvoke[*TokensConfig](i).Config, nil
	})
}

// RegisterKeyset registers the tokens.Keyset platform's RegisterTokenIssuer builds the issuer over.
//
// Prerequisites: *TokensConfig.
func RegisterKeyset(i do.Injector) {
	do.Provide(i, func(i do.Injector) (tokens.Keyset, error) {
		cfg, err := do.Invoke[*TokensConfig](i)
		if err != nil {
			return nil, err
		}

		return cfg.Keyset()
	})
}
