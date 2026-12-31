package delivery_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/delivery"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/jwt"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/ptr"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/response"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

type stubTx struct{}

func (stubTx) Execute(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type stubAudit struct{}

func (stubAudit) Record(context.Context, audit.Entry) error { return nil }

type stubCompanyRepo struct {
	company domain.Company
}

func (r *stubCompanyRepo) GetDefault(context.Context) (domain.Company, error) {
	return r.company, nil
}

func (r *stubCompanyRepo) GetByID(_ context.Context, id string) (domain.Company, error) {
	if r.company.ID != id {
		return domain.Company{}, domain.ErrCompanyNotFound
	}
	return r.company, nil
}

func (r *stubCompanyRepo) Create(_ context.Context, c domain.Company) error {
	r.company = c
	return nil
}

func (r *stubCompanyRepo) Update(_ context.Context, c domain.Company) error {
	if r.company.Version != c.Version {
		return domain.ErrConflictStale
	}
	c.Version++
	r.company = c
	return nil
}

type stubLocationRepo struct {
	items map[string]domain.Location
	taken bool
}

func (r *stubLocationRepo) GetByID(_ context.Context, companyID, id string) (domain.Location, error) {
	l, ok := r.items[id]
	if !ok || l.CompanyID != companyID {
		return domain.Location{}, domain.ErrLocationNotFound
	}
	return l, nil
}

func (r *stubLocationRepo) GetByIDs(context.Context, string, []string) ([]domain.Location, error) {
	return nil, nil
}

func (r *stubLocationRepo) List(_ context.Context, companyID, _, _ string) ([]domain.Location, error) {
	var out []domain.Location
	for _, l := range r.items {
		if l.CompanyID == companyID {
			out = append(out, l)
		}
	}
	return out, nil
}

func (r *stubLocationRepo) Create(context.Context, domain.Location) error { return nil }

func (r *stubLocationRepo) Update(_ context.Context, l domain.Location) error {
	if r.taken {
		return domain.ErrLocationCodeTaken
	}
	existing, ok := r.items[l.ID]
	if !ok || existing.CompanyID != l.CompanyID {
		return domain.ErrLocationNotFound
	}
	if existing.Version != l.Version {
		return domain.ErrConflictStale
	}
	l.Version++
	r.items[l.ID] = l
	return nil
}

type stubLocationReader struct {
	items []domain.LocationSummary
}

func (r *stubLocationReader) Get(_ context.Context, companyID, locationID string) (domain.LocationSummary, error) {
	for _, it := range r.items {
		if it.CompanyID == companyID && it.ID == locationID {
			return it, nil
		}
	}
	return domain.LocationSummary{}, domain.ErrLocationNotFound
}

func (r *stubLocationReader) GetByIDs(context.Context, string, []string) ([]domain.LocationSummary, error) {
	return nil, nil
}

func (r *stubLocationReader) ListActive(_ context.Context, companyID, locType string) ([]domain.LocationSummary, error) {
	var out []domain.LocationSummary
	for _, it := range r.items {
		if it.CompanyID != companyID || it.Status != domain.LocationStatusActive {
			continue
		}
		if locType != "" && it.Type != locType {
			continue
		}
		out = append(out, it)
	}
	return out, nil
}

type stubAccessResolver struct {
	perms map[string]map[string]struct{}
}

func (r *stubAccessResolver) Resolve(_ context.Context, s middleware.Subject) (middleware.Access, error) {
	return middleware.Access{
		Active:      true,
		Permissions: r.perms[s.UserID],
	}, nil
}

func newTestCompanyRouter(t *testing.T, taxReady func(context.Context, string) (bool, error)) (*fiber.App, *jwt.Manager, *stubAccessResolver, string, string) {
	t.Helper()

	priv, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	tokens, err := jwt.NewManager(jwt.Config{
		Issuer:     "test-api",
		Audience:   "test-api",
		SigningKey: priv,
	})
	require.NoError(t, err)

	loc, err := time.LoadLocation("Asia/Jakarta")
	require.NoError(t, err)

	comp := domain.NewCompany("Yuli", time.Now().UTC())
	warehouse := domain.NewLocation(comp.ID, domain.LocationTypeWarehouse, "GDG", "Gudang Utama", time.Now().UTC())

	resolver := &stubAccessResolver{perms: make(map[string]map[string]struct{})}
	guard := middleware.NewGuard(tokens, resolver)

	cfg := config.Config{
		App: config.App{
			Env:             "test",
			Name:            "test-api",
			Timezone:        loc,
			ShutdownTimeout: time.Second,
		},
		HTTP: config.HTTP{
			Addr:      "127.0.0.1:0",
			BodyLimit: 1024 * 1024,
		},
		Auth: config.Auth{
			LockoutMaxAttempts: 5,
			LockoutDuration:    time.Minute,
			AccessTokenTTL:     15 * time.Minute,
			SessionIdleTTL:     time.Hour,
			SessionMaxTTL:      24 * time.Hour,
		},
	}

	app := platform.NewApp(cfg, zap.NewNop(), nil)

	// Minimal deps for Routes; auth routes require non-nil Repos only when hit,
	// and registerCompanyRoutes wires company + location endpoints.
	deps := &delivery.Deps{
		HTTP:     app.HTTP,
		Config:   cfg,
		Log:      zap.NewNop(),
		Tx:       stubTx{},
		Audit:    stubAudit{},
		Tokens:   tokens,
		Guard:    guard,
		TaxReady: taxReady,
		Companies: &stubCompanyRepo{
			company: comp,
		},
		Locations: &stubLocationRepo{
			items: map[string]domain.Location{warehouse.ID: warehouse},
		},
		LocationReader: &stubLocationReader{
			items: []domain.LocationSummary{
				{
					ID:        warehouse.ID,
					CompanyID: comp.ID,
					Type:      domain.LocationTypeWarehouse,
					Code:      warehouse.Code,
					Name:      warehouse.Name,
					Status:    domain.LocationStatusActive,
				},
			},
		},
	}
	require.NoError(t, delivery.Routes(app.API, deps))
	return app.HTTP, tokens, resolver, comp.ID, warehouse.ID
}

func issueAccessToken(t *testing.T, tokens *jwt.Manager, userID, companyID string) string {
	t.Helper()
	tok, err := tokens.GenerateToken(jwt.TokenPayload{
		UserID:    userID,
		CompanyID: companyID,
		SessionID: idgen.New(),
		Duration:  15 * time.Minute,
	})
	require.NoError(t, err)
	return tok
}

func doJSONReq(t *testing.T, app *fiber.App, method, path, token string, body any) *http.Response {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := app.Test(req)
	require.NoError(t, err)
	return resp
}

func TestCompanyHandlers_PermissionsAndFlow(t *testing.T) {
	t.Parallel()

	app, tokens, resolver, compID, locID := newTestCompanyRouter(t, nil)

	plainUser := idgen.New()
	adminUser := idgen.New()
	ownerUser := idgen.New()

	resolver.perms[plainUser] = nil
	resolver.perms[adminUser] = map[string]struct{}{"org.company.manage": {}}
	resolver.perms[ownerUser] = map[string]struct{}{"org.company.manage": {}, "org.company_tax.manage": {}}

	plainTok := issueAccessToken(t, tokens, plainUser, compID)
	adminTok := issueAccessToken(t, tokens, adminUser, compID)
	ownerTok := issueAccessToken(t, tokens, ownerUser, compID)

	t.Run("lookup available to any logged-in user and not shadowed by :id", func(t *testing.T) {
		resp := doJSONReq(t, app, http.MethodGet, "/api/v1/locations/lookup", plainTok, nil)
		defer func() { _ = resp.Body.Close() }()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var env response.Envelope
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&env))
		assert.True(t, env.Success)
	})

	t.Run("GET /company requires org.company.manage", func(t *testing.T) {
		resp := doJSONReq(t, app, http.MethodGet, "/api/v1/company", plainTok, nil)
		defer func() { _ = resp.Body.Close() }()
		assert.Equal(t, http.StatusForbidden, resp.StatusCode)

		respOK := doJSONReq(t, app, http.MethodGet, "/api/v1/company", adminTok, nil)
		defer func() { _ = respOK.Body.Close() }()
		assert.Equal(t, http.StatusOK, respOK.StatusCode)
	})

	t.Run("PUT /company/tax requires org.company_tax.manage and returns 409 when TaxReady is nil", func(t *testing.T) {
		respForbidden := doJSONReq(t, app, http.MethodPut, "/api/v1/company/tax", adminTok, map[string]any{
			"is_pkp":  true,
			"version": 1,
		})
		defer func() { _ = respForbidden.Body.Close() }()
		assert.Equal(t, http.StatusForbidden, respForbidden.StatusCode)

		respTax := doJSONReq(t, app, http.MethodPut, "/api/v1/company/tax", ownerTok, map[string]any{
			"is_pkp":    true,
			"pkp_since": "2027-03-01",
			"npwp":      "01.234.567.8-901.000",
			"version":   1,
		})
		defer func() { _ = respTax.Body.Close() }()
		assert.Equal(t, http.StatusConflict, respTax.StatusCode)

		var env response.Envelope
		require.NoError(t, json.NewDecoder(respTax.Body).Decode(&env))
		require.NotNil(t, env.Error)
		assert.Equal(t, "TAX_NOT_CONFIGURED", env.Error.Code)
	})

	t.Run("PUT /company updates profile and detects stale version", func(t *testing.T) {
		resp := doJSONReq(t, app, http.MethodPut, "/api/v1/company", adminTok, map[string]any{
			"name":    "Yuli Jaya",
			"npwp":    ptr.Ptr("01.234.567.8-901.000"),
			"version": 1,
		})
		defer func() { _ = resp.Body.Close() }()
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		respStale := doJSONReq(t, app, http.MethodPut, "/api/v1/company", adminTok, map[string]any{
			"name":    "Yuli Stale",
			"version": 1,
		})
		defer func() { _ = respStale.Body.Close() }()
		assert.Equal(t, http.StatusConflict, respStale.StatusCode)

		var env response.Envelope
		require.NoError(t, json.NewDecoder(respStale.Body).Decode(&env))
		require.NotNil(t, env.Error)
		assert.Equal(t, "CONFLICT_STALE", env.Error.Code)
	})

	t.Run("GET and PUT /locations/:id", func(t *testing.T) {
		respGet := doJSONReq(t, app, http.MethodGet, "/api/v1/locations/"+locID, adminTok, nil)
		defer func() { _ = respGet.Body.Close() }()
		assert.Equal(t, http.StatusOK, respGet.StatusCode)

		respPut := doJSONReq(t, app, http.MethodPut, "/api/v1/locations/"+locID, adminTok, map[string]any{
			"code":    "GDG01",
			"name":    "Gudang Barat",
			"version": 1,
		})
		defer func() { _ = respPut.Body.Close() }()
		assert.Equal(t, http.StatusOK, respPut.StatusCode)
	})

	t.Run("PUT /company/tax rejects missing is_pkp with 422 and leaves company unchanged", func(t *testing.T) {
		respBefore := doJSONReq(t, app, http.MethodGet, "/api/v1/company", adminTok, nil)
		defer func() { _ = respBefore.Body.Close() }()
		require.Equal(t, http.StatusOK, respBefore.StatusCode)
		var envBefore response.Envelope
		require.NoError(t, json.NewDecoder(respBefore.Body).Decode(&envBefore))

		resp := doJSONReq(t, app, http.MethodPut, "/api/v1/company/tax", ownerTok, map[string]any{
			"version": 2,
		})
		defer func() { _ = resp.Body.Close() }()
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode)

		var env response.Envelope
		require.NoError(t, json.NewDecoder(resp.Body).Decode(&env))
		require.NotNil(t, env.Error)
		assert.Equal(t, "VALIDATION_ERROR", env.Error.Code)

		respAfter := doJSONReq(t, app, http.MethodGet, "/api/v1/company", adminTok, nil)
		defer func() { _ = respAfter.Body.Close() }()
		require.Equal(t, http.StatusOK, respAfter.StatusCode)
		var envAfter response.Envelope
		require.NoError(t, json.NewDecoder(respAfter.Body).Decode(&envAfter))
		assert.Equal(t, envBefore.Data, envAfter.Data)
	})

	t.Run("BR-WRH-OFC-CMP-001 POST and DELETE /locations are not registered", func(t *testing.T) {
		respPost := doJSONReq(t, app, http.MethodPost, "/api/v1/locations", adminTok, map[string]any{
			"code": "GDG02",
			"name": "Gudang Baru",
		})
		defer func() { _ = respPost.Body.Close() }()
		assert.Contains(t, []int{http.StatusNotFound, http.StatusMethodNotAllowed}, respPost.StatusCode)

		respDel := doJSONReq(t, app, http.MethodDelete, "/api/v1/locations/"+locID, adminTok, nil)
		defer func() { _ = respDel.Body.Close() }()
		assert.Contains(t, []int{http.StatusNotFound, http.StatusMethodNotAllowed}, respDel.StatusCode)
	})
}
