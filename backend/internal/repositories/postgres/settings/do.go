package settings

import (
	"context"

	platformrecording "github.com/primandproper/platform-go/v16/recording"
	platformsettings "github.com/primandproper/platform-go/v16/settings"
	"github.com/primandproper/primitives-go/v3/database"
	"github.com/primandproper/primitives-go/v3/observability/logging"
	"github.com/primandproper/primitives-go/v3/observability/metrics"
	"github.com/primandproper/primitives-go/v3/observability/tracing"

	"github.com/samber/do/v2"
)

// RegisterSettingsRepository registers the settings store with the injector.
func RegisterSettingsRepository(i do.Injector) {
	do.Provide[platformsettings.Store](i, func(i do.Injector) (platformsettings.Store, error) {
		return ProvideSettingsRepository(
			do.MustInvoke[context.Context](i),
			do.MustInvoke[logging.Logger](i),
			do.MustInvoke[tracing.Provider](i),
			do.MustInvoke[metrics.Provider](i),
			do.MustInvoke[database.Client](i),
			do.MustInvoke[*platformrecording.Recorder](i),
		)
	})
}
