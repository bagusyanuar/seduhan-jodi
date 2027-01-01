package delivery

import (
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/loginhistory"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/response"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/middleware"
)

// LoginHistoryHandler serves admin login attempt history HTTP endpoints.
type LoginHistoryHandler struct {
	list *loginhistory.ListUsecase
}

// NewLoginHistoryHandler constructs a LoginHistoryHandler.
func NewLoginHistoryHandler(list *loginhistory.ListUsecase) *LoginHistoryHandler {
	return &LoginHistoryHandler{list: list}
}

// List returns paginated login attempts for the caller's company, newest first.
func (h *LoginHistoryHandler) List(c fiber.Ctx) error {
	sub, ok := middleware.SubjectFrom(c)
	if !ok {
		return response.Fail(c, fiber.StatusUnauthorized, "UNAUTHENTICATED", "Sesi login tidak ditemukan")
	}

	filter, fieldErrors := parseLoginAttemptFilter(c)
	if len(fieldErrors) > 0 {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim belum valid", fieldErrors)
	}

	params := response.ParsePagination(c)
	items, total, err := h.list.List(
		c.Context(),
		sub.CompanyID,
		filter,
		domain.ListParams{
			Page:    params.Page,
			PerPage: params.PerPage,
		},
	)
	if err != nil {
		return err
	}

	out := make([]LoginAttemptResponse, 0, len(items))
	for _, it := range items {
		out = append(out, toLoginAttemptResponse(it))
	}
	return response.SuccessWithMeta(c, fiber.StatusOK, "", out, response.NewMeta(params.Page, params.PerPage, total))
}

func parseLoginAttemptFilter(c fiber.Ctx) (domain.LoginAttemptFilter, map[string][]string) {
	var filter domain.LoginAttemptFilter
	errs := make(map[string][]string)

	if raw := strings.TrimSpace(c.Query("user_id")); raw != "" {
		parsed, err := idgen.Parse(raw)
		if err != nil {
			errs["user_id"] = []string{"harus berupa UUID yang valid"}
		} else {
			filter.UserID = &parsed
		}
	}

	if raw := strings.TrimSpace(c.Query("succeeded")); raw != "" {
		val, err := strconv.ParseBool(raw)
		if err != nil {
			errs["succeeded"] = []string{"harus berupa boolean"}
		} else {
			filter.Succeeded = &val
		}
	}

	if raw := strings.TrimSpace(c.Query("from")); raw != "" {
		t, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			errs["from"] = []string{"harus berupa waktu RFC3339 yang valid"}
		} else {
			filter.From = &t
		}
	}

	if raw := strings.TrimSpace(c.Query("to")); raw != "" {
		t, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			errs["to"] = []string{"harus berupa waktu RFC3339 yang valid"}
		} else {
			filter.To = &t
		}
	}

	return filter, errs
}

func toLoginAttemptResponse(item loginhistory.LoginAttemptItem) LoginAttemptResponse {
	var userRef *UserRefResponse
	if item.User != nil {
		userRef = &UserRefResponse{
			ID:   item.User.ID,
			Name: item.User.Name,
		}
	}
	return LoginAttemptResponse{
		ID:            item.Attempt.ID,
		Identifier:    item.Attempt.Identifier,
		User:          userRef,
		Succeeded:     item.Attempt.Succeeded,
		FailureReason: item.Attempt.FailureReason,
		IP:            item.Attempt.IP,
		UserAgent:     item.Attempt.UserAgent,
		CreatedAt:     item.Attempt.CreatedAt,
	}
}
