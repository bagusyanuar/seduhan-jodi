package platform

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
)

// ErrServiceNotFound is returned by Resolve when no service of type T has been registered.
var ErrServiceNotFound = errors.New("platform: service not registered")

// Services is a typed, concurrency-safe service registry, one per process.
// Modules registered earlier (org first) provide query readers and guards for later modules.
type Services struct {
	mu    sync.RWMutex
	items map[reflect.Type]any
}

// NewServices creates an empty service registry.
func NewServices() *Services {
	return &Services{
		items: make(map[reflect.Type]any),
	}
}

// Provide registers v under type T. Registering the same type twice returns an error.
func Provide[T any](s *Services, v T) error {
	if s == nil {
		return errors.New("platform: services registry is nil")
	}
	t := reflect.TypeFor[T]()

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.items == nil {
		s.items = make(map[reflect.Type]any)
	}
	if _, exists := s.items[t]; exists {
		return fmt.Errorf("platform: service %s already registered", t)
	}
	s.items[t] = v
	return nil
}

// Resolve retrieves the registered service of type T, or returns ErrServiceNotFound wrapped with the type name.
func Resolve[T any](s *Services) (T, error) {
	var zero T
	t := reflect.TypeFor[T]()
	if s == nil {
		return zero, fmt.Errorf("%w: %s", ErrServiceNotFound, t)
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	v, ok := s.items[t]
	if !ok {
		return zero, fmt.Errorf("%w: %s", ErrServiceNotFound, t)
	}
	return v.(T), nil
}
