package authkeys_test

import (
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/authkeys"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
)

func writePrivateKeyPEM(t *testing.T, dir, name string) (string, *jwt.Manager) {
	t.Helper()
	priv, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)

	der := x509.MarshalPKCS1PrivateKey(priv)
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: der})
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, pemBytes, 0o600))

	mgr, err := jwt.NewManager(jwt.Config{
		Issuer:     "warehouse-api",
		Audience:   "warehouse-api",
		SigningKey: priv,
	})
	require.NoError(t, err)
	return path, mgr
}

func writePublicKeyPEM(t *testing.T, dir, name string) (string, string) {
	t.Helper()
	priv, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)

	der, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	require.NoError(t, err)
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, pemBytes, 0o600))

	kid, err := jwt.KeyID(&priv.PublicKey)
	require.NoError(t, err)
	return path, kid
}

func TestLoad_ValidKeyAndPreviousKeys(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	privPath, _ := writePrivateKeyPEM(t, dir, "jwt.pem")
	prevPath, prevKid := writePublicKeyPEM(t, dir, "prev.pem")

	mgr, err := authkeys.Load(config.Auth{
		PrivateKeyFile:         privPath,
		PreviousPublicKeyFiles: []string{prevPath},
	}, "warehouse-api")
	require.NoError(t, err)

	tok, err := mgr.GenerateToken(jwt.TokenPayload{
		UserID:    "u1",
		CompanyID: "c1",
		SessionID: "s1",
		Duration:  time.Minute,
	})
	require.NoError(t, err)

	claims, err := mgr.ParseToken(tok)
	require.NoError(t, err)
	assert.Equal(t, "u1", claims.UserID())

	jwks := mgr.JWKS()
	require.Len(t, jwks.Keys, 2)
	assert.Equal(t, mgr.SigningKeyID(), jwks.Keys[0].Kid)
	assert.Equal(t, prevKid, jwks.Keys[1].Kid)
}

func TestLoad_MissingAndInvalidKeys(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	badPath := filepath.Join(dir, "bad.pem")
	const secretMarker = "SUPER_SECRET_PEM_CONTENT_SHOULD_NOT_LEAK"
	require.NoError(t, os.WriteFile(badPath, []byte(secretMarker), 0o600))

	_, err := authkeys.Load(config.Auth{}, "warehouse-api")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "AUTH_JWT_PRIVATE_KEY_FILE")

	_, err = authkeys.Load(config.Auth{PrivateKeyFile: filepath.Join(dir, "missing.pem")}, "warehouse-api")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "AUTH_JWT_PRIVATE_KEY_FILE")

	_, err = authkeys.Load(config.Auth{PrivateKeyFile: badPath}, "warehouse-api")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "AUTH_JWT_PRIVATE_KEY_FILE")
	assert.NotContains(t, err.Error(), secretMarker)
}

func TestLoad_RejectsWeakRSAKeys(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	weakPriv, err := jwt.GenerateRSAKeyPair(1024)
	require.NoError(t, err)

	weakPrivPath := filepath.Join(dir, "weak-priv.pem")
	require.NoError(t, os.WriteFile(weakPrivPath, pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(weakPriv),
	}), 0o600))

	_, err = authkeys.Load(config.Auth{PrivateKeyFile: weakPrivPath}, "warehouse-api")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "AUTH_JWT_PRIVATE_KEY_FILE")

	strongPrivPath, _ := writePrivateKeyPEM(t, dir, "strong-priv.pem")
	weakPubDER, err := x509.MarshalPKIXPublicKey(&weakPriv.PublicKey)
	require.NoError(t, err)
	weakPubPath := filepath.Join(dir, "weak-pub.pem")
	require.NoError(t, os.WriteFile(weakPubPath, pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: weakPubDER,
	}), 0o600))

	_, err = authkeys.Load(config.Auth{
		PrivateKeyFile:         strongPrivPath,
		PreviousPublicKeyFiles: []string{weakPubPath},
	}, "warehouse-api")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "AUTH_JWT_PREVIOUS_PUBLIC_KEY_FILES")
}
