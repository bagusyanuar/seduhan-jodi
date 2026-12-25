package jwt_test

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"testing"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
)

func newKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	k, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	return k
}

func newManager(t *testing.T, key *rsa.PrivateKey, issuer, audience string, previous ...*rsa.PublicKey) *jwt.Manager {
	t.Helper()
	m, err := jwt.NewManager(jwt.Config{Issuer: issuer, Audience: audience, SigningKey: key, PreviousKeys: previous})
	require.NoError(t, err)
	return m
}

func TestNewManager_Validation(t *testing.T) {
	_, err := jwt.NewManager(jwt.Config{Issuer: "i", Audience: "a"})
	assert.ErrorIs(t, err, jwt.ErrInvalidConfig)

	_, err = jwt.NewManager(jwt.Config{SigningKey: newKey(t)})
	assert.ErrorIs(t, err, jwt.ErrInvalidConfig)
}

func TestGenerateAndParse(t *testing.T) {
	m := newManager(t, newKey(t), "yuli-api", "yuli")

	token, err := m.GenerateToken(jwt.TokenPayload{
		UserID: "user-1", CompanyID: "company-1", OutletID: "outlet-1", DeviceID: "device-1", SessionID: "s-1",
		Duration: time.Minute,
	})
	require.NoError(t, err)

	claims, err := m.ParseToken(token)
	require.NoError(t, err)
	assert.Equal(t, "user-1", claims.UserID())
	assert.Equal(t, "company-1", claims.CompanyID)
	assert.Equal(t, "outlet-1", claims.OutletID)
	assert.Equal(t, "device-1", claims.DeviceID)
	assert.Equal(t, "s-1", claims.SessionID)

	_, err = m.GenerateToken(jwt.TokenPayload{Duration: time.Minute})
	assert.ErrorIs(t, err, jwt.ErrInvalidConfig)
	_, err = m.GenerateToken(jwt.TokenPayload{UserID: "u"})
	assert.ErrorIs(t, err, jwt.ErrInvalidConfig)
}

func TestParse_RejectsOtherSystem(t *testing.T) {
	yuli := newManager(t, newKey(t), "yuli-api", "yuli")
	cafe := newManager(t, newKey(t), "cafe-api", "cafe")

	token, err := yuli.GenerateToken(jwt.TokenPayload{UserID: "u", Duration: time.Minute})
	require.NoError(t, err)

	_, err = cafe.ParseToken(token)
	assert.ErrorIs(t, err, jwt.ErrInvalidToken)
}

func TestParse_ChecksIssuerAndAudience(t *testing.T) {
	key := newKey(t)
	issuerA := newManager(t, key, "issuer-a", "aud")
	issuerB := newManager(t, key, "issuer-b", "aud")
	audB := newManager(t, key, "issuer-a", "aud-b")

	token, err := issuerA.GenerateToken(jwt.TokenPayload{UserID: "u", Duration: time.Minute})
	require.NoError(t, err)

	_, err = issuerB.ParseToken(token)
	assert.ErrorIs(t, err, jwt.ErrInvalidToken, "same key, different issuer")
	_, err = audB.ParseToken(token)
	assert.ErrorIs(t, err, jwt.ErrInvalidToken, "same key, different audience")
}

func TestParse_Expired(t *testing.T) {
	key := newKey(t)
	m := newManager(t, key, "i", "a")
	kid, err := jwt.KeyID(&key.PublicKey)
	require.NoError(t, err)

	past := time.Now().Add(-time.Hour)
	tok := gojwt.NewWithClaims(gojwt.SigningMethodRS256, jwt.Claims{RegisteredClaims: gojwt.RegisteredClaims{
		Issuer: "i", Audience: gojwt.ClaimStrings{"a"}, Subject: "u",
		IssuedAt: gojwt.NewNumericDate(past), ExpiresAt: gojwt.NewNumericDate(past.Add(time.Minute)),
	}})
	tok.Header["kid"] = kid
	signed, err := tok.SignedString(key)
	require.NoError(t, err)

	_, err = m.ParseToken(signed)
	assert.ErrorIs(t, err, jwt.ErrTokenExpired)
}

func TestParse_RejectsWrongAlgorithmAndMissingKid(t *testing.T) {
	key := newKey(t)
	m := newManager(t, key, "i", "a")
	kid, _ := jwt.KeyID(&key.PublicKey)
	claims := jwt.Claims{RegisteredClaims: gojwt.RegisteredClaims{
		Issuer: "i", Audience: gojwt.ClaimStrings{"a"}, Subject: "u",
		ExpiresAt: gojwt.NewNumericDate(time.Now().Add(time.Minute)),
	}}

	hs := gojwt.NewWithClaims(gojwt.SigningMethodHS256, claims)
	hs.Header["kid"] = kid
	signed, err := hs.SignedString([]byte("secret"))
	require.NoError(t, err)
	_, err = m.ParseToken(signed)
	assert.ErrorIs(t, err, jwt.ErrInvalidToken, "HS256 is rejected")

	noKid := gojwt.NewWithClaims(gojwt.SigningMethodRS256, claims)
	signed, err = noKid.SignedString(key)
	require.NoError(t, err)
	_, err = m.ParseToken(signed)
	assert.ErrorIs(t, err, jwt.ErrInvalidToken, "missing kid is rejected")

	_, err = m.ParseToken("garbage")
	assert.ErrorIs(t, err, jwt.ErrInvalidToken)
}

func TestKeyRotation(t *testing.T) {
	oldKey := newKey(t)
	newKeyPair := newKey(t)

	oldManager := newManager(t, oldKey, "i", "a")
	token, err := oldManager.GenerateToken(jwt.TokenPayload{UserID: "u", Duration: time.Minute})
	require.NoError(t, err)

	rotated := newManager(t, newKeyPair, "i", "a", &oldKey.PublicKey)
	_, err = rotated.ParseToken(token)
	assert.NoError(t, err, "tokens signed with the previous key stay valid")

	jwks := rotated.JWKS()
	require.Len(t, jwks.Keys, 2)
	assert.Equal(t, rotated.SigningKeyID(), jwks.Keys[0].Kid, "signing key listed first")
	assert.Equal(t, "RS256", jwks.Keys[0].Alg)

	withoutOld := newManager(t, newKeyPair, "i", "a")
	_, err = withoutOld.ParseToken(token)
	assert.ErrorIs(t, err, jwt.ErrInvalidToken, "dropped key is no longer accepted")
}

func TestPEMParsing(t *testing.T) {
	key := newKey(t)

	pkcs1 := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	parsed, err := jwt.ParsePrivateKeyFromPEM(pkcs1)
	require.NoError(t, err)
	assert.True(t, parsed.Equal(key))

	pkcs8Bytes, err := x509.MarshalPKCS8PrivateKey(key)
	require.NoError(t, err)
	parsed, err = jwt.ParsePrivateKeyFromPEM(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8Bytes}))
	require.NoError(t, err)
	assert.True(t, parsed.Equal(key))

	pubBytes, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	require.NoError(t, err)
	pub, err := jwt.ParsePublicKeyFromPEM(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes}))
	require.NoError(t, err)
	assert.True(t, pub.Equal(&key.PublicKey))

	_, err = jwt.ParsePrivateKeyFromPEM([]byte("nope"))
	assert.ErrorIs(t, err, jwt.ErrInvalidKey)
	_, err = jwt.ParsePublicKeyFromPEM([]byte("nope"))
	assert.ErrorIs(t, err, jwt.ErrInvalidKey)
	_, err = jwt.KeyID(nil)
	assert.ErrorIs(t, err, jwt.ErrInvalidKey)
}
