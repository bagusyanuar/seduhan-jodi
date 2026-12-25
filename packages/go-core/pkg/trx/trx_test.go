package trx_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
)

func TestTrx_InTransaction(t *testing.T) {
	assert.False(t, trx.InTransaction(context.Background()))
	assert.Nil(t, trx.GetDB(context.Background(), nil))
}
