package platform_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform"
)

type testService interface {
	Ping() string
}

type testServiceImpl struct{}

func (testServiceImpl) Ping() string { return "pong" }

func TestServices_ProvideAndResolve(t *testing.T) {
	t.Parallel()

	s := platform.NewServices()
	require.NoError(t, platform.Provide[testService](s, testServiceImpl{}))

	got, err := platform.Resolve[testService](s)
	require.NoError(t, err)
	assert.Equal(t, "pong", got.Ping())
}

func TestServices_ProvideDuplicate(t *testing.T) {
	t.Parallel()

	s := platform.NewServices()
	require.NoError(t, platform.Provide[testService](s, testServiceImpl{}))

	err := platform.Provide[testService](s, testServiceImpl{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "already registered")
}

func TestServices_ResolveMissing(t *testing.T) {
	t.Parallel()

	s := platform.NewServices()
	_, err := platform.Resolve[testService](s)
	require.ErrorIs(t, err, platform.ErrServiceNotFound)
	assert.Contains(t, err.Error(), "testService")
}

func TestServices_NilRegistry(t *testing.T) {
	t.Parallel()

	require.Error(t, platform.Provide[testService](nil, testServiceImpl{}))

	_, err := platform.Resolve[testService](nil)
	require.ErrorIs(t, err, platform.ErrServiceNotFound)
}
