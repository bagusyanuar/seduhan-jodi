package delivery_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sort"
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
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

type historyAttemptRepo struct {
	attempts []domain.LoginAttempt
}

func (r *historyAttemptRepo) Create(_ context.Context, a domain.LoginAttempt) error {
	r.attempts = append(r.attempts, a)
	return nil
}

func (r *historyAttemptRepo) List(_ context.Context, companyID string, filter domain.LoginAttemptFilter, params domain.ListParams) ([]domain.LoginAttempt, int64, error) {
	var matched []domain.LoginAttempt
	for _, a := range r.attempts {
		if a.CompanyID != companyID {
			continue
		}
		if filter.UserID != nil && (a.UserID == nil || *a.UserID != *filter.UserID) {
			continue
		}
		if filter.Succeeded != nil && a.Succeeded != *filter.Succeeded {
			continue
		}
		if filter.From != nil && a.CreatedAt.Before(*filter.From) {
			continue
		}
		if filter.To != nil && a.CreatedAt.After(*filter.To) {
			continue
		}
		matched = append(matched, a)
	}

	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})

	total := int64(len(matched))
	start := params.Offset()
	if start >= len(matched) {
		return []domain.LoginAttempt{}, total, nil
	}
	end := start + params.PerPage
	if params.PerPage <= 0 || end > len(matched) {
		end = len(matched)
	}
	return matched[start:end], total, nil
}

type historyUserReader struct {
	users map[string]domain.UserSummary
	calls int
}

func (r *historyUserReader) GetByIDs(_ context.Context, _ string, ids []string) ([]domain.UserSummary, error) {
	r.calls++
	out := make([]domain.UserSummary, 0, len(ids))
	for _, id := range ids {
		if u, ok := r.users[id]; ok {
			out = append(out, u)
		}
	}
	return out, nil
}

type historyResolver struct {
	byUser map[string]middleware.Access
}

func (r *historyResolver) Resolve(_ context.Context, sub middleware.Subject) (middleware.Access, error) {
	acc, ok := r.byUser[sub.UserID]
	if !ok {
		return middleware.Access{}, errors.New("not found")
	}
	return acc, nil
}

func TestLoginHistoryHandler_PermissionsFiltersPaginationAndDTO(t *testing.T) {
	priv, err := jwt.GenerateRSAKeyPair(2048)
	require.NoError(t, err)
	jwtMgr, err := jwt.NewManager(jwt.Config{
		Issuer:     "warehouse-api",
		Audience:   "warehouse-api",
		SigningKey: priv,
	})
	require.NoError(t, err)

	companyID := idgen.New()
	adminID := idgen.New()
	staffID := idgen.New()
	sessionAdmin := idgen.New()
	sessionStaff := idgen.New()
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

	reasonWrong := domain.FailureReasonWrongPassword
	reasonUnknown := domain.FailureReasonUnknownIdentifier
	ip := "127.0.0.1"
	ua := "Mozilla/5.0"

	attemptsRepo := &historyAttemptRepo{
		attempts: []domain.LoginAttempt{
			{
				ID:            idgen.New(),
				CompanyID:     companyID,
				Identifier:    "unknown@example.com",
				UserID:        nil,
				Succeeded:     false,
				FailureReason: &reasonUnknown,
				IP:            &ip,
				UserAgent:     &ua,
				CreatedAt:     now.Add(-30 * time.Minute),
			},
			{
				ID:            idgen.New(),
				CompanyID:     companyID,
				Identifier:    "staff1",
				UserID:        &staffID,
				Succeeded:     false,
				FailureReason: &reasonWrong,
				IP:            &ip,
				UserAgent:     &ua,
				CreatedAt:     now.Add(-20 * time.Minute),
			},
			{
				ID:         idgen.New(),
				CompanyID:  companyID,
				Identifier: "admin1",
				UserID:     &adminID,
				Succeeded:  true,
				IP:         &ip,
				UserAgent:  &ua,
				CreatedAt:  now.Add(-10 * time.Minute),
			},
		},
	}
	userReader := &historyUserReader{
		users: map[string]domain.UserSummary{
			adminID: {ID: adminID, Name: "Admin Satu"},
			staffID: {ID: staffID, Name: "Staff Satu"},
		},
	}

	resolver := &historyResolver{
		byUser: map[string]middleware.Access{
			adminID: {
				Active:      true,
				Permissions: map[string]struct{}{"org.login_history.view": {}},
			},
			staffID: {
				Active:      true,
				Permissions: map[string]struct{}{},
			},
		},
	}

	app := fiber.New()
	api := app.Group("/api/v1")
	require.NoError(t, delivery.Routes(api, &delivery.Deps{
		HTTP: app,
		Config: config.Config{
			Auth: config.Auth{
				LockoutDuration: time.Minute,
			},
		},
		Log:           zap.NewNop(),
		Tx:            &testTx{},
		Audit:         testAudit{},
		Tokens:        jwtMgr,
		Guard:         middleware.NewGuard(jwtMgr, resolver),
		LoginAttempts: attemptsRepo,
		UserReader:    userReader,
	}))

	adminToken, err := jwtMgr.GenerateToken(jwt.TokenPayload{
		UserID:    adminID,
		CompanyID: companyID,
		SessionID: sessionAdmin,
		Duration:  15 * time.Minute,
	})
	require.NoError(t, err)
	staffToken, err := jwtMgr.GenerateToken(jwt.TokenPayload{
		UserID:    staffID,
		CompanyID: companyID,
		SessionID: sessionStaff,
		Duration:  15 * time.Minute,
	})
	require.NoError(t, err)

	testCfg := fiber.TestConfig{Timeout: 5 * time.Second}

	// 1. Unauthenticated -> 401
	reqUnauth := httptest.NewRequest(http.MethodGet, "/api/v1/login-attempts", nil)
	respUnauth, err := app.Test(reqUnauth, testCfg)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, respUnauth.StatusCode)
	var errUnauth struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	require.NoError(t, json.NewDecoder(respUnauth.Body).Decode(&errUnauth))
	assert.Equal(t, "UNAUTHENTICATED", errUnauth.Error.Code)

	// 2. Missing org.login_history.view permission -> 403
	reqForbidden := httptest.NewRequest(http.MethodGet, "/api/v1/login-attempts", nil)
	reqForbidden.Header.Set("Authorization", "Bearer "+staffToken)
	respForbidden, err := app.Test(reqForbidden, testCfg)
	require.NoError(t, err)
	assert.Equal(t, http.StatusForbidden, respForbidden.StatusCode)
	var errForbidden struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	require.NoError(t, json.NewDecoder(respForbidden.Body).Decode(&errForbidden))
	assert.Equal(t, "FORBIDDEN", errForbidden.Error.Code)

	// 3. Admin gets 200, newest first, user omitted for unrecognized identifier, 1 batch query
	reqOK := httptest.NewRequest(http.MethodGet, "/api/v1/login-attempts?page=1&per_page=10", nil)
	reqOK.Header.Set("Authorization", "Bearer "+adminToken)
	respOK, err := app.Test(reqOK, testCfg)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, respOK.StatusCode)
	assert.Equal(t, 1, userReader.calls)

	var listEnv struct {
		Success bool                     `json:"success"`
		Data    []map[string]interface{} `json:"data"`
		Meta    struct {
			Pagination struct {
				Page       int   `json:"page"`
				PerPage    int   `json:"per_page"`
				TotalData  int64 `json:"total_data"`
				TotalPages int   `json:"total_pages"`
			} `json:"pagination"`
		} `json:"meta"`
	}
	require.NoError(t, json.NewDecoder(respOK.Body).Decode(&listEnv))
	assert.True(t, listEnv.Success)
	assert.Equal(t, int64(3), listEnv.Meta.Pagination.TotalData)
	require.Len(t, listEnv.Data, 3)

	assert.Equal(t, "admin1", listEnv.Data[0]["identifier"])
	assert.NotNil(t, listEnv.Data[0]["user"])
	assert.Nil(t, listEnv.Data[0]["failure_reason"])

	assert.Equal(t, "staff1", listEnv.Data[1]["identifier"])
	assert.Equal(t, domain.FailureReasonWrongPassword, listEnv.Data[1]["failure_reason"])

	assert.Equal(t, "unknown@example.com", listEnv.Data[2]["identifier"])
	_, hasUserKey := listEnv.Data[2]["user"]
	assert.False(t, hasUserKey, "user field must be omitted when identifier is unrecognized")
	assert.Equal(t, domain.FailureReasonUnknownIdentifier, listEnv.Data[2]["failure_reason"])

	// 4. Filter by user_id, succeeded, from, to + pagination
	reqFiltered := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/login-attempts?user_id="+staffID+"&succeeded=false&from="+now.Add(-25*time.Minute).Format(time.RFC3339)+"&to="+now.Add(-15*time.Minute).Format(time.RFC3339),
		nil,
	)
	reqFiltered.Header.Set("Authorization", "Bearer "+adminToken)
	respFiltered, err := app.Test(reqFiltered, testCfg)
	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, respFiltered.StatusCode)

	var filteredEnv struct {
		Data []delivery.LoginAttemptResponse `json:"data"`
	}
	require.NoError(t, json.NewDecoder(respFiltered.Body).Decode(&filteredEnv))
	require.Len(t, filteredEnv.Data, 1)
	assert.Equal(t, "staff1", filteredEnv.Data[0].Identifier)

	// 5. Invalid query parameters -> 422 VALIDATION_ERROR
	reqInvalid := httptest.NewRequest(http.MethodGet, "/api/v1/login-attempts?user_id=not-a-uuid&succeeded=maybe&from=bad-date", nil)
	reqInvalid.Header.Set("Authorization", "Bearer "+adminToken)
	respInvalid, err := app.Test(reqInvalid, testCfg)
	require.NoError(t, err)
	assert.Equal(t, http.StatusUnprocessableEntity, respInvalid.StatusCode)
	var errInvalid struct {
		Error struct {
			Code    string              `json:"code"`
			Details map[string][]string `json:"details"`
		} `json:"error"`
	}
	require.NoError(t, json.NewDecoder(respInvalid.Body).Decode(&errInvalid))
	assert.Equal(t, "VALIDATION_ERROR", errInvalid.Error.Code)
	assert.Contains(t, errInvalid.Error.Details, "user_id")
	assert.Contains(t, errInvalid.Error.Details, "succeeded")
	assert.Contains(t, errInvalid.Error.Details, "from")
}
