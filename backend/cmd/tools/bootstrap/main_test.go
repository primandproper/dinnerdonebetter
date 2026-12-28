package main

import (
	"testing"

	databasecfg "github.com/primandproper/primitives-go/v3/database/config"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ConnectionDetails.String redacts the password, so a config that hands it to the driver
// compiles and then cannot log in.
func TestBootstrapClientConfig_connectionStrings(T *testing.T) {
	T.Parallel()

	T.Run("carry the password", func(t *testing.T) {
		t.Parallel()

		cfg := &bootstrapClientConfig{connDetails: databasecfg.ConnectionDetails{
			Host:     "localhost",
			Port:     5432,
			Username: "user",
			Password: "hunter2",
			Database: "db",
			SSLMode:  databasecfg.SSLModeDisable,
		}}

		for _, connString := range []string{cfg.GetReadConnectionString(), cfg.GetWriteConnectionString()} {
			parsed, err := pgx.ParseConfig(connString)
			require.NoError(t, err)
			assert.Equal(t, "hunter2", parsed.Password)
			assert.Nil(t, parsed.TLSConfig)
		}
	})
}
