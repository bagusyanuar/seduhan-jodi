package logger_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/logger"
)

func TestNew_Levels(t *testing.T) {
	prod, err := logger.New(logger.Config{Env: "production", Service: "warehouse-api"})
	require.NoError(t, err)
	assert.False(t, prod.Core().Enabled(zapcore.DebugLevel))
	assert.True(t, prod.Core().Enabled(zapcore.InfoLevel))

	dev, err := logger.New(logger.Config{Env: "development"})
	require.NoError(t, err)
	assert.True(t, dev.Core().Enabled(zapcore.DebugLevel))

	warn, err := logger.New(logger.Config{Env: "production", Level: "warn"})
	require.NoError(t, err)
	assert.False(t, warn.Core().Enabled(zapcore.InfoLevel))

	_, err = logger.New(logger.Config{Level: "loud"})
	assert.Error(t, err)

	assert.NotNil(t, logger.Nop())
}
