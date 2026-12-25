// Package idgen generates identifiers. Every primary key in this project is a
// UUID v7: time-ordered, so new rows append to the end of B-tree indexes, and
// safe to generate on devices (go-data-modeling.md, offline-sync.md).
package idgen

import (
	"fmt"

	"github.com/google/uuid"
)

// New returns a new UUID v7 string. It panics only if the system random source fails.
func New() string {
	return uuid.Must(uuid.NewV7()).String()
}

// Parse validates s as a UUID and returns it in canonical lowercase form.
func Parse(s string) (string, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return "", fmt.Errorf("idgen: invalid uuid %q: %w", s, err)
	}
	return id.String(), nil
}

// IsValid reports whether s is a valid UUID.
func IsValid(s string) bool {
	_, err := uuid.Parse(s)
	return err == nil
}

// OrDefault returns s when it is a valid UUID, otherwise a new UUID v7.
// Use it for client-generated IDs: accept the device's ID, generate one only when empty.
func OrDefault(s string) string {
	if s == "" {
		return New()
	}
	if id, err := Parse(s); err == nil {
		return id
	}
	return New()
}
