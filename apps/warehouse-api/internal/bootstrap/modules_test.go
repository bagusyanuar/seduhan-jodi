package bootstrap

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/logger"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform"
	platformconfig "github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
)

func TestMigrations_PlatformFirst(t *testing.T) {
	mods := Migrations()
	require.NotEmpty(t, mods)
	require.Equal(t, "platform", mods[0].Name)
	require.NotNil(t, mods[0].FS)
}

func TestRegister_NoModulesYet(t *testing.T) {
	cfg := platformconfig.Config{
		App: platformconfig.App{
			Env:             "development",
			Name:            "warehouse-api-test",
			Timezone:        time.UTC,
			ShutdownTimeout: time.Second,
		},
	}
	log := logger.Nop()

	app := platform.NewApp(cfg, log, nil)
	require.NoError(t, Register(app))

	w := platform.NewWorker(cfg, log, nil)
	require.NoError(t, RegisterConsumers(w))
}
