package outbox

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
)

func TestValidateEvent(t *testing.T) {
	t.Parallel()

	base := func() Event {
		return Event{
			ID:            idgen.New(),
			Type:          "sales.order_paid",
			Version:       1,
			CompanyID:     idgen.New(),
			AggregateType: "sales.order",
			AggregateID:   idgen.New(),
			OccurredAt:    time.Now().UTC(),
			Payload:       json.RawMessage(`{"ok":true}`),
		}
	}

	require.NoError(t, validateEvent(base()))

	cases := []struct {
		name   string
		mutate func(*Event)
	}{
		{name: "empty ID", mutate: func(e *Event) { e.ID = "" }},
		{name: "empty Type", mutate: func(e *Event) { e.Type = "" }},
		{name: "version < 1", mutate: func(e *Event) { e.Version = 0 }},
		{name: "empty CompanyID", mutate: func(e *Event) { e.CompanyID = "" }},
		{name: "empty AggregateType", mutate: func(e *Event) { e.AggregateType = "" }},
		{name: "empty AggregateID", mutate: func(e *Event) { e.AggregateID = "" }},
		{name: "zero OccurredAt", mutate: func(e *Event) { e.OccurredAt = time.Time{} }},
		{name: "invalid JSON payload", mutate: func(e *Event) { e.Payload = json.RawMessage(`{bad`) }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ev := base()
			tc.mutate(&ev)
			require.ErrorIs(t, validateEvent(ev), ErrInvalidEvent)
		})
	}
}
