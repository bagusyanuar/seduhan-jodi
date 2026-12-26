package database

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
	"gorm.io/gorm"
)

func TestZapGormLogger_ParamsFilterOmitsParameterValues(t *testing.T) {
	t.Parallel()

	core, logs := observer.New(zap.DebugLevel)
	l := newZapGormLogger(zap.New(core))

	// Verify zapGormLogger satisfies gorm.ParamsFilter.
	var pf gorm.ParamsFilter = l
	sql, params := pf.ParamsFilter(context.Background(), "SELECT * FROM users WHERE password_hash = $1", "s3cret-hash")
	assert.Equal(t, "SELECT * FROM users WHERE password_hash = $1", sql)
	assert.Nil(t, params)

	l.Trace(context.Background(), time.Now(), func() (string, int64) {
		return sql, 0
	}, errors.New("boom"))

	entries := logs.All()
	require.Len(t, entries, 1)
	sqlField := entries[0].ContextMap()["sql"]
	assert.Equal(t, "SELECT * FROM users WHERE password_hash = $1", sqlField)
	assert.NotContains(t, sqlField, "s3cret-hash")
}
