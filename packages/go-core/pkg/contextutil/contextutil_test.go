package contextutil_test

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
)

func TestScopeInContext(t *testing.T) {
	ctx := context.Background()
	assert.False(t, contextutil.ScopeFrom(ctx).IsAuthenticated())
	_, err := contextutil.RequireScope(ctx)
	assert.ErrorIs(t, err, contextutil.ErrUnauthenticated)

	ctx = contextutil.WithScope(ctx, contextutil.Scope{
		UserID: "u", CompanyID: "c", OutletID: "o", LocationID: "l", DeviceID: "d",
	})
	s, err := contextutil.RequireScope(ctx)
	require.NoError(t, err)
	assert.Equal(t, "u", s.UserID)
	assert.Equal(t, "u", contextutil.UserID(ctx))
	assert.Equal(t, "c", contextutil.CompanyID(ctx))
	assert.Equal(t, "o", contextutil.OutletID(ctx))
	assert.Equal(t, "l", contextutil.LocationID(ctx))
	assert.Equal(t, "d", contextutil.DeviceID(ctx))

	ctx = contextutil.WithSupervisorID(ctx, "spv")
	ctx = contextutil.WithRequestID(ctx, "req-1")
	assert.Equal(t, "spv", contextutil.SupervisorID(ctx))
	assert.Equal(t, "req-1", contextutil.RequestID(ctx))
	assert.Equal(t, "", contextutil.SupervisorID(context.Background()))
}

func TestFiberHelpersReachUsecaseContext(t *testing.T) {
	app := fiber.New()

	// usecaseLike stands in for a usecase: it only sees context.Context.
	usecaseLike := func(ctx context.Context) contextutil.Scope { return contextutil.ScopeFrom(ctx) }

	var got contextutil.Scope
	var supervisor, requestID string
	app.Get("/", func(c fiber.Ctx) error {
		contextutil.SetRequestID(c, "req-9")
		contextutil.SetScope(c, contextutil.Scope{UserID: "u-1", CompanyID: "c-1"})
		contextutil.SetSupervisorID(c, "spv-1")

		got = usecaseLike(c.Context())
		supervisor = contextutil.SupervisorID(c.Context())
		requestID = contextutil.RequestID(c.Context())
		assert.Equal(t, "u-1", contextutil.GetScope(c).UserID)
		return c.SendStatus(fiber.StatusNoContent)
	})

	resp, err := app.Test(httptest.NewRequest("GET", "/", nil))
	require.NoError(t, err)
	assert.Equal(t, fiber.StatusNoContent, resp.StatusCode)
	assert.Equal(t, "u-1", got.UserID)
	assert.Equal(t, "c-1", got.CompanyID)
	assert.Equal(t, "spv-1", supervisor)
	assert.Equal(t, "req-9", requestID)
}
