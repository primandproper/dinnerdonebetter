package dbcleaner

import (
	"github.com/primandproper/platform-go/v16/authentication/passwordreset"
	"github.com/primandproper/platform-go/v16/authentication/signin/devices"
	"github.com/primandproper/platform-go/v16/authentication/signin/refreshtokens"
	"github.com/primandproper/primitives-go/v3/authentication/oauth2server"
	platformerrors "github.com/primandproper/primitives-go/v3/errors"
	"github.com/primandproper/primitives-go/v3/observability/logging"
	"github.com/primandproper/primitives-go/v3/observability/metrics"
	"github.com/primandproper/primitives-go/v3/observability/tracing"

	"github.com/samber/do/v2"
)

// RegisterDBCleaner registers the DB cleaner with the injector.
func RegisterDBCleaner(i do.Injector) {
	do.Provide[*Job](i, func(i do.Injector) (*Job, error) {
		store := do.MustInvoke[oauth2server.Store](i)

		sweeper, ok := store.(oauth2server.Sweeper)
		if !ok {
			return nil, platformerrors.Newf("the oauth2 store %T has nothing to sweep it with", store)
		}

		return NewDBCleaner(
			do.MustInvoke[logging.Logger](i),
			do.MustInvoke[tracing.Provider](i),
			do.MustInvoke[metrics.Provider](i),
			sweeper,
			do.MustInvoke[*passwordreset.SQLStore](i),
			do.MustInvoke[*refreshtokens.SQLStore](i),
			do.MustInvoke[*devices.SQLStore](i),
		)
	})
}
