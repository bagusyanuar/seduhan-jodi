package bootstrap

import (
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/logger"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform"
	platformconfig "github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
)

func TestMigrations_PlatformAndOrgFirst(t *testing.T) {
	mods := Migrations()
	require.Len(t, mods, 2)
	require.Equal(t, "platform", mods[0].Name)
	require.NotNil(t, mods[0].FS)
	require.Equal(t, "org", mods[1].Name)
	require.NotNil(t, mods[1].FS)
}

func TestRegister_AndRegisterConsumers(t *testing.T) {
	priv, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	keyPath := filepath.Join(t.TempDir(), "jwt.pem")
	pemBytes := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(priv),
	})
	require.NoError(t, os.WriteFile(keyPath, pemBytes, 0o600))

	cfg := platformconfig.Config{
		App: platformconfig.App{
			Env:             "development",
			Name:            "warehouse-api-test",
			Timezone:        time.UTC,
			ShutdownTimeout: time.Second,
		},
		HTTP: platformconfig.HTTP{
			AllowedOrigins: []string{"http://localhost:5173"},
		},
		Auth: platformconfig.Auth{
			PrivateKeyFile: keyPath,
		},
	}
	log := logger.Nop()

	app := platform.NewApp(cfg, log, nil)
	require.NoError(t, Register(app))

	_, err = platform.Resolve[*jwt.Manager](app.Services)
	require.NoError(t, err)
	_, err = platform.Resolve[domain.CompanyReader](app.Services)
	require.NoError(t, err)
	_, err = platform.Resolve[domain.LocationReader](app.Services)
	require.NoError(t, err)
	_, err = platform.Resolve[domain.UserReader](app.Services)
	require.NoError(t, err)

	w := platform.NewWorker(cfg, log, nil)
	require.NoError(t, RegisterConsumers(w))

	_, err = platform.Resolve[domain.CompanyReader](w.Services)
	require.NoError(t, err)
	_, err = platform.Resolve[domain.LocationReader](w.Services)
	require.NoError(t, err)
	_, err = platform.Resolve[domain.UserReader](w.Services)
	require.NoError(t, err)
}
