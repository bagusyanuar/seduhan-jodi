package outbox_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/outbox"
)

func TestNewEvent_FillsIDAndPayload(t *testing.T) {
	t.Parallel()

	companyID := idgen.New()
	aggID := idgen.New()
	occurred := time.Date(2026, 12, 26, 10, 0, 0, 0, time.FixedZone("WIB", 7*3600))
	data := map[string]any{"order_no": "SO-001", "total": 25000}

	ev, err := outbox.NewEvent("sales.order_paid", 1, companyID, "sales.order", aggID, occurred, data)
	require.NoError(t, err)

	parsed, err := uuid.Parse(ev.ID)
	require.NoError(t, err)
	assert.Equal(t, uuid.Version(7), parsed.Version())

	assert.Equal(t, "sales.order_paid", ev.Type)
	assert.Equal(t, 1, ev.Version)
	assert.Equal(t, companyID, ev.CompanyID)
	assert.Equal(t, "sales.order", ev.AggregateType)
	assert.Equal(t, aggID, ev.AggregateID)
	assert.Equal(t, time.UTC, ev.OccurredAt.Location())
	assert.True(t, occurred.Equal(ev.OccurredAt))

	var decoded map[string]any
	require.NoError(t, json.Unmarshal(ev.Payload, &decoded))
	assert.Equal(t, "SO-001", decoded["order_no"])
	assert.Equal(t, float64(25000), decoded["total"])
}

func TestNewEvent_MarshalError(t *testing.T) {
	t.Parallel()

	_, err := outbox.NewEvent("sales.order_paid", 1, idgen.New(), "sales.order", idgen.New(), time.Now(), make(chan int))
	require.Error(t, err)
}
