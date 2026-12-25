// Package jwt issues and verifies RS256 access tokens and exposes the public
// keys as a JWKS (go-authentication.md). Each system (Yuli, Seduhan Jodi) runs
// its own Manager with its own keys, issuer, and audience; a token from one
// system is rejected by the other.
package jwt

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrInvalidToken  = errors.New("jwt: invalid token")
	ErrTokenExpired  = errors.New("jwt: token has expired")
	ErrInvalidKey    = errors.New("jwt: invalid RSA key")
	ErrInvalidConfig = errors.New("jwt: invalid configuration")
)

// Claims is the access token payload. The user ID is the standard `sub` claim.
type Claims struct {
	CompanyID string `json:"company_id,omitempty"`
	OutletID  string `json:"outlet_id,omitempty"`
	DeviceID  string `json:"device_id,omitempty"`
	SessionID string `json:"sid,omitempty"`
	jwt.RegisteredClaims
}

// UserID returns the authenticated user ID (`sub`).
func (c *Claims) UserID() string { return c.Subject }

// TokenPayload carries the values embedded in a new token.
type TokenPayload struct {
	UserID    string
	CompanyID string
	OutletID  string
	DeviceID  string
	SessionID string
	Duration  time.Duration
}

// Config configures a Manager.
type Config struct {
	// Issuer (`iss`) written into and required on every token, for example "https://api.yuli.example".
	Issuer string
	// Audience (`aud`) written into and required on every token.
	Audience string
	// SigningKey signs new tokens. Its public half is always accepted for verification.
	SigningKey *rsa.PrivateKey
	// PreviousKeys are older public keys still accepted during key rotation.
	PreviousKeys []*rsa.PublicKey
	// Leeway tolerates small clock differences when checking exp, nbf, and iat.
	Leeway time.Duration
}

// JWK is one RSA public key in a JSON Web Key Set.
type JWK struct {
	Kty string `json:"kty"`
	Use string `json:"use"`
	Alg string `json:"alg"`
	Kid string `json:"kid"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// JWKS is the payload served at /.well-known/jwks.json.
type JWKS struct {
	Keys []JWK `json:"keys"`
}

// Manager issues and verifies RS256 tokens.
type Manager struct {
	signingKey *rsa.PrivateKey
	signingKid string
	publicKeys map[string]*rsa.PublicKey
	keyOrder   []string
	issuer     string
	audience   string
	leeway     time.Duration
}

// NewManager validates cfg and returns a Manager.
func NewManager(cfg Config) (*Manager, error) {
	if cfg.SigningKey == nil {
		return nil, fmt.Errorf("%w: signing key is required", ErrInvalidConfig)
	}
	if cfg.Issuer == "" || cfg.Audience == "" {
		return nil, fmt.Errorf("%w: issuer and audience are required", ErrInvalidConfig)
	}

	m := &Manager{
		signingKey: cfg.SigningKey,
		publicKeys: make(map[string]*rsa.PublicKey),
		issuer:     cfg.Issuer,
		audience:   cfg.Audience,
		leeway:     cfg.Leeway,
	}

	kid, err := KeyID(&cfg.SigningKey.PublicKey)
	if err != nil {
		return nil, err
	}
	m.signingKid = kid
	m.addPublicKey(kid, &cfg.SigningKey.PublicKey)

	for _, pub := range cfg.PreviousKeys {
		if pub == nil {
			continue
		}
		prevKid, err := KeyID(pub)
		if err != nil {
			return nil, err
		}
		m.addPublicKey(prevKid, pub)
	}
	return m, nil
}

func (m *Manager) addPublicKey(kid string, pub *rsa.PublicKey) {
	if _, exists := m.publicKeys[kid]; exists {
		return
	}
	m.publicKeys[kid] = pub
	m.keyOrder = append(m.keyOrder, kid)
}

// SigningKeyID returns the `kid` written into new tokens.
func (m *Manager) SigningKeyID() string { return m.signingKid }

// GenerateToken issues a signed RS256 token.
func (m *Manager) GenerateToken(p TokenPayload) (string, error) {
	if p.UserID == "" {
		return "", fmt.Errorf("%w: user id is required", ErrInvalidConfig)
	}
	if p.Duration <= 0 {
		return "", fmt.Errorf("%w: duration must be positive", ErrInvalidConfig)
	}

	now := time.Now()
	claims := Claims{
		CompanyID: p.CompanyID,
		OutletID:  p.OutletID,
		DeviceID:  p.DeviceID,
		SessionID: p.SessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Audience:  jwt.ClaimStrings{m.audience},
			Subject:   p.UserID,
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(p.Duration)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	token.Header["kid"] = m.signingKid
	return token.SignedString(m.signingKey)
}

// ParseToken verifies the signature (RS256 only, key chosen by `kid`), expiry,
// issuer, and audience, and returns the claims.
func (m *Manager) ParseToken(tokenString string) (*Claims, error) {
	claims := &Claims{}
	_, err := jwt.ParseWithClaims(tokenString, claims, m.keyFunc,
		jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}),
		jwt.WithIssuer(m.issuer),
		jwt.WithAudience(m.audience),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithLeeway(m.leeway),
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrInvalidToken
	}
	if claims.Subject == "" {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

func (m *Manager) keyFunc(t *jwt.Token) (any, error) {
	kid, _ := t.Header["kid"].(string)
	if kid == "" {
		return nil, errors.New("missing kid")
	}
	pub, ok := m.publicKeys[kid]
	if !ok {
		return nil, fmt.Errorf("unknown kid %q", kid)
	}
	return pub, nil
}

// JWKS returns every accepted public key, signing key first.
func (m *Manager) JWKS() JWKS {
	keys := make([]JWK, 0, len(m.keyOrder))
	for _, kid := range m.keyOrder {
		pub := m.publicKeys[kid]
		keys = append(keys, JWK{
			Kty: "RSA",
			Use: "sig",
			Alg: "RS256",
			Kid: kid,
			N:   base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
			E:   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
		})
	}
	return JWKS{Keys: keys}
}

// KeyID derives a deterministic key ID from a public key (first 8 bytes of the
// SHA-256 of its PKIX encoding, base64url).
func KeyID(pub *rsa.PublicKey) (string, error) {
	if pub == nil {
		return "", ErrInvalidKey
	}
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrInvalidKey, err)
	}
	sum := sha256.Sum256(der)
	return base64.RawURLEncoding.EncodeToString(sum[:8]), nil
}

// GenerateRSAKeyPair creates a new RSA key pair (use at least 2048 bits).
func GenerateRSAKeyPair(bits int) (*rsa.PrivateKey, error) {
	return rsa.GenerateKey(rand.Reader, bits)
}

// ParsePrivateKeyFromPEM parses an RSA private key (PKCS#1 or PKCS#8 PEM).
func ParsePrivateKeyFromPEM(pemBytes []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, ErrInvalidKey
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err == nil {
		if key, ok := parsed.(*rsa.PrivateKey); ok {
			return key, nil
		}
	}
	return nil, ErrInvalidKey
}

// ParsePublicKeyFromPEM parses an RSA public key (PKIX or PKCS#1 PEM).
func ParsePublicKeyFromPEM(pemBytes []byte) (*rsa.PublicKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, ErrInvalidKey
	}
	if parsed, err := x509.ParsePKIXPublicKey(block.Bytes); err == nil {
		if key, ok := parsed.(*rsa.PublicKey); ok {
			return key, nil
		}
	}
	if key, err := x509.ParsePKCS1PublicKey(block.Bytes); err == nil {
		return key, nil
	}
	return nil, ErrInvalidKey
}
