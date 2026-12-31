package delivery

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/company"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/response"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/validator"
)

// CompanyHandler serves company profile, tax status, and location HTTP endpoints.
type CompanyHandler struct {
	svc      *company.Service
	timezone *time.Location
}

// NewCompanyHandler constructs a CompanyHandler.
func NewCompanyHandler(svc *company.Service, timezone *time.Location) *CompanyHandler {
	if timezone == nil {
		timezone = time.UTC
	}
	return &CompanyHandler{
		svc:      svc,
		timezone: timezone,
	}
}

// GetCompany returns the company profile, tax status, and read-only system info.
func (h *CompanyHandler) GetCompany(c fiber.Ctx) error {
	view, err := h.svc.GetCompany(c.Context())
	if err != nil {
		return mapCompanyError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "", companyResponseFromView(view, h.timezone))
}

// UpdateCompany updates the company profile.
func (h *CompanyHandler) UpdateCompany(c fiber.Ctx) error {
	var req UpdateCompanyRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "Format data tidak bisa dibaca")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	view, err := h.svc.UpdateProfile(c.Context(), company.UpdateProfileInput{
		Name:       req.Name,
		LegalName:  req.LegalName,
		Address:    req.Address,
		City:       req.City,
		PostalCode: req.PostalCode,
		Phone:      req.Phone,
		Email:      req.Email,
		NPWP:       req.NPWP,
		Version:    req.Version,
	})
	if err != nil {
		return mapCompanyError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Profil perusahaan berhasil diperbarui", companyResponseFromView(view, h.timezone))
}

// UpdateTax updates PKP status, confirmation date, and optionally NPWP.
func (h *CompanyHandler) UpdateTax(c fiber.Ctx) error {
	var req UpdateTaxRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "Format data tidak bisa dibaca")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	view, err := h.svc.UpdateTax(c.Context(), company.UpdateTaxInput{
		IsPKP:    *req.IsPKP,
		PKPSince: req.PKPSince,
		NPWP:     req.NPWP,
		Version:  req.Version,
	})
	if err != nil {
		return mapCompanyError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Status pajak berhasil diperbarui", companyResponseFromView(view, h.timezone))
}

// ListLocations returns paginated locations for the caller's company.
func (h *CompanyHandler) ListLocations(c fiber.Ctx) error {
	p := response.ParsePagination(c)
	locs, err := h.svc.ListLocations(c.Context())
	if err != nil {
		return mapCompanyError(c, err)
	}

	paged, meta := paginateSlice(locs, p.Page, p.PerPage)
	items := make([]LocationResponse, 0, len(paged))
	for _, l := range paged {
		items = append(items, locationResponseFromDomain(l))
	}
	return response.SuccessWithMeta(c, fiber.StatusOK, "", items, meta)
}

// LookupLocations returns active locations for pickers and the app header.
func (h *CompanyHandler) LookupLocations(c fiber.Ctx) error {
	p := response.ParsePagination(c)
	locType := fiber.Query(c, "type", "")
	search := fiber.Query(c, "search", "")

	locs, err := h.svc.LookupLocations(c.Context(), locType, search)
	if err != nil {
		return mapCompanyError(c, err)
	}

	paged, meta := paginateSlice(locs, p.Page, p.PerPage)
	items := make([]LocationLookupItemResponse, 0, len(paged))
	for _, l := range paged {
		items = append(items, locationLookupFromSummary(l))
	}
	return response.SuccessWithMeta(c, fiber.StatusOK, "", items, meta)
}

// GetLocation returns a single location detail by ID.
func (h *CompanyHandler) GetLocation(c fiber.Ctx) error {
	loc, err := h.svc.GetLocation(c.Context(), c.Params("id"))
	if err != nil {
		return mapCompanyError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "", locationResponseFromDomain(loc))
}

// UpdateLocation updates a location's editable fields.
func (h *CompanyHandler) UpdateLocation(c fiber.Ctx) error {
	var req UpdateLocationRequest
	if err := c.Bind().Body(&req); err != nil {
		return response.Fail(c, fiber.StatusBadRequest, "INVALID_BODY", "Format data tidak bisa dibaca")
	}
	if ok, err := response.ValidateOrFail(c, req); !ok {
		return err
	}

	loc, err := h.svc.UpdateLocation(c.Context(), c.Params("id"), company.UpdateLocationInput{
		Code:       req.Code,
		Name:       req.Name,
		Address:    req.Address,
		City:       req.City,
		PostalCode: req.PostalCode,
		Phone:      req.Phone,
		Version:    req.Version,
	})
	if err != nil {
		return mapCompanyError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Lokasi berhasil diperbarui", locationResponseFromDomain(loc))
}

func paginateSlice[T any](items []T, page, perPage int) ([]T, *response.Meta) {
	total := int64(len(items))
	start := (page - 1) * perPage
	if start >= len(items) {
		return nil, response.NewMeta(page, perPage, total)
	}
	end := min(start+perPage, len(items))
	return items[start:end], response.NewMeta(page, perPage, total)
}

func mapCompanyError(c fiber.Ctx, err error) error {
	var fieldErrs validator.FieldErrors
	if errors.As(err, &fieldErrs) {
		return response.FailWithDetails(c, fiber.StatusUnprocessableEntity, "VALIDATION_ERROR", "Data yang dikirim belum valid", fieldErrs)
	}

	switch {
	case errors.Is(err, company.ErrNPWPChangeForbidden):
		return response.Fail(c, fiber.StatusForbidden, "FORBIDDEN", "NPWP tidak bisa diubah saat status PKP aktif")
	case errors.Is(err, domain.ErrTaxNotConfigured):
		return response.Fail(c, fiber.StatusConflict, "TAX_NOT_CONFIGURED", "Fitur pajak belum tersedia")
	case errors.Is(err, domain.ErrConflictStale):
		return response.Fail(c, fiber.StatusConflict, "CONFLICT_STALE", "Data sudah diubah oleh pengguna lain, silakan muat ulang")
	case errors.Is(err, domain.ErrLocationCodeTaken):
		return response.Fail(c, fiber.StatusConflict, "LOCATION_CODE_TAKEN", "Kode lokasi sudah digunakan")
	case errors.Is(err, domain.ErrCompanyNotFound), errors.Is(err, domain.ErrLocationNotFound), errors.Is(err, domain.ErrNotFound):
		return response.Fail(c, fiber.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan")
	default:
		return err
	}
}
