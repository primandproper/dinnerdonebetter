package waitlists

import (
	platformrecording "github.com/primandproper/platform-go/v15/recording"
	platformwaitlists "github.com/primandproper/platform-go/v15/waitlists"
	"github.com/primandproper/primitives-go/v3/database"
	"github.com/primandproper/primitives-go/v3/observability/logging"
	"github.com/primandproper/primitives-go/v3/observability/metrics"
	"github.com/primandproper/primitives-go/v3/observability/tracing"

	"github.com/samber/do/v2"
)

// RegisterWaitlistsRepository registers the waitlists store with the injector.
func RegisterWaitlistsRepository(i do.Injector) {
	do.Provide[platformwaitlists.Store](i, func(i do.Injector) (platformwaitlists.Store, error) {
		return ProvideWaitlistsRepository(
			do.MustInvoke[logging.Logger](i),
			do.MustInvoke[tracing.Provider](i),
			do.MustInvoke[metrics.Provider](i),
			do.MustInvoke[database.Client](i),
			do.MustInvoke[*platformrecording.Recorder](i),
		)
	})
}
