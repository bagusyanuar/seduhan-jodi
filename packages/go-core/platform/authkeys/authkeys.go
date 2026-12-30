// Package authkeys loads RSA signing and verification keys into a jwt.Manager.
package authkeys

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
)

const minRSAKeyBits = 2048

// Load reads AUTH_JWT_PRIVATE_KEY_FILE and any previous public keys, then constructs a
// jwt.Manager with issuer and audience set to appName. Returned errors never include file contents.
func Load(cfg config.Auth, appName string) (*jwt.Manager, error) {
	if strings.TrimSpace(cfg.PrivateKeyFile) == "" {
		return nil, errors.New("authkeys: AUTH_JWT_PRIVATE_KEY_FILE is required")
	}

	privPEM, err := os.ReadFile(cfg.PrivateKeyFile)
	if err != nil {
		return nil, fmt.Errorf("authkeys: failed to read AUTH_JWT_PRIVATE_KEY_FILE (%s): %w", cfg.PrivateKeyFile, err)
	}

	privKey, err := jwt.ParsePrivateKeyFromPEM(privPEM)
	if err != nil {
		return nil, fmt.Errorf("authkeys: invalid PEM in AUTH_JWT_PRIVATE_KEY_FILE (%s): %w", cfg.PrivateKeyFile, err)
	}
	if privKey.N.BitLen() < minRSAKeyBits {
		return nil, fmt.Errorf("authkeys: AUTH_JWT_PRIVATE_KEY_FILE (%s) must be at least %d bits, got %d", cfg.PrivateKeyFile, minRSAKeyBits, privKey.N.BitLen())
	}

	prevKeys := make([]*rsa.PublicKey, 0, len(cfg.PreviousPublicKeyFiles))
	for _, path := range cfg.PreviousPublicKeyFiles {
		trimmed := strings.TrimSpace(path)
		if trimmed == "" {
			continue
		}
		pubPEM, err := os.ReadFile(trimmed)
		if err != nil {
			return nil, fmt.Errorf("authkeys: failed to read AUTH_JWT_PREVIOUS_PUBLIC_KEY_FILES entry (%s): %w", trimmed, err)
		}
		pubKey, err := jwt.ParsePublicKeyFromPEM(pubPEM)
		if err != nil {
			return nil, fmt.Errorf("authkeys: invalid PEM in AUTH_JWT_PREVIOUS_PUBLIC_KEY_FILES entry (%s): %w", trimmed, err)
		}
		if pubKey.N.BitLen() < minRSAKeyBits {
			return nil, fmt.Errorf("authkeys: AUTH_JWT_PREVIOUS_PUBLIC_KEY_FILES entry (%s) must be at least %d bits, got %d", trimmed, minRSAKeyBits, pubKey.N.BitLen())
		}
		prevKeys = append(prevKeys, pubKey)
	}

	mgr, err := jwt.NewManager(jwt.Config{
		Issuer:       appName,
		Audience:     appName,
		SigningKey:   privKey,
		PreviousKeys: prevKeys,
	})
	if err != nil {
		return nil, fmt.Errorf("authkeys: failed to initialize jwt manager: %w", err)
	}
	return mgr, nil
}
