// Package company implements company profile, tax status, and location management use cases.
package company

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/validator"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

const currencyIDR = "IDR"

var (
	npwpPattern         = regexp.MustCompile(`^[0-9]{15,16}$`)
	locationCodePattern = regexp.MustCompile(`^[A-Z0-9]{2,10}$`)
	npwpStripper        = strings.NewReplacer(".", "", "-", "")

	// ErrNPWPChangeForbidden is returned when PUT /company tries to change NPWP while PKP is active.
	ErrNPWPChangeForbidden = errors.New("company: cannot change NPWP while PKP is active; use PUT /company/tax")
)

// Deps holds dependencies for company and location use cases.
type Deps struct {
	Tx             trx.Manager
	Audit          audit.Recorder
	Companies      domain.CompanyRepository
	Locations      domain.LocationRepository
	LocationReader domain.LocationReader
	Timezone       *time.Location
	TaxReady       func(ctx context.Context, companyID string) (bool, error)
}

// Service implements company profile, tax status, and location operations.
type Service struct {
	deps Deps
	now  func() time.Time
}

// NewService constructs a company Service.
func NewService(deps Deps) *Service {
	if deps.Timezone == nil {
		deps.Timezone = time.UTC
	}
	return &Service{
		deps: deps,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

// TaxView represents the company's tax status and whether the PKP switch is locked.
type TaxView struct {
	IsPKP    bool
	PKPSince *time.Time
	Locked   bool
}

// CompanyView combines the company record with computed tax lock, timezone, and currency.
type CompanyView struct {
	Company  domain.Company
	Tax      TaxView
	Timezone string
	Currency string
}

// UpdateProfileInput holds validated input for updating company profile fields.
type UpdateProfileInput struct {
	Name       string
	LegalName  *string
	Address    *string
	City       *string
	PostalCode *string
	Phone      *string
	Email      *string
	NPWP       *string
	Version    int
}

// UpdateTaxInput holds input for updating PKP status, confirmation date, and NPWP.
type UpdateTaxInput struct {
	IsPKP    bool
	PKPSince *string
	NPWP     *string
	Version  int
}

// UpdateLocationInput holds input for updating a location.
type UpdateLocationInput struct {
	Code       string
	Name       string
	Address    *string
	City       *string
	PostalCode *string
	Phone      *string
	Version    int
}

// GetCompany returns the caller's company profile, tax status, and read-only system info.
func (s *Service) GetCompany(ctx context.Context) (CompanyView, error) {
	scope := contextutil.ScopeFrom(ctx)
	c, err := s.deps.Companies.GetByID(ctx, scope.CompanyID)
	if err != nil {
		return CompanyView{}, err
	}
	return s.toCompanyView(ctx, c)
}

// UpdateProfile updates the company profile with optimistic concurrency and NPWP rules.
func (s *Service) UpdateProfile(ctx context.Context, in UpdateProfileInput) (CompanyView, error) {
	normNPWP, err := normalizeAndValidateNPWP(in.NPWP)
	if err != nil {
		return CompanyView{}, err
	}

	scope := contextutil.ScopeFrom(ctx)
	existing, err := s.deps.Companies.GetByID(ctx, scope.CompanyID)
	if err != nil {
		return CompanyView{}, err
	}

	if existing.IsPKP && !sameStringPtr(existing.NPWP, normNPWP) {
		return CompanyView{}, ErrNPWPChangeForbidden
	}

	if in.Version != existing.Version {
		return CompanyView{}, domain.ErrConflictStale
	}

	updated := existing
	updated.Name = in.Name
	updated.LegalName = in.LegalName
	updated.Address = in.Address
	updated.City = in.City
	updated.PostalCode = in.PostalCode
	updated.Phone = in.Phone
	updated.Email = in.Email
	updated.NPWP = normNPWP
	updated.Version = in.Version
	updated.UpdatedAt = s.now()
	if scope.UserID != "" {
		uid := scope.UserID
		updated.UpdatedBy = &uid
	}

	if err := s.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		if err := s.deps.Companies.Update(txCtx, updated); err != nil {
			return err
		}
		return s.deps.Audit.Record(txCtx, audit.Entry{
			Action:     "org.company.update",
			EntityType: "org.company",
			EntityID:   existing.ID,
			Before:     companyAuditSnapshot(existing),
			After:      companyAuditSnapshot(updated),
		})
	}); err != nil {
		return CompanyView{}, err
	}

	updated.Version = existing.Version + 1
	return s.toCompanyView(ctx, updated)
}

// UpdateTax updates PKP status, confirmation date, and optionally NPWP.
func (s *Service) UpdateTax(ctx context.Context, in UpdateTaxInput) (CompanyView, error) {
	fieldErrs := make(validator.FieldErrors)

	var pkpSince *time.Time
	if in.PKPSince != nil && strings.TrimSpace(*in.PKPSince) != "" {
		parsed, err := time.ParseInLocation(time.DateOnly, strings.TrimSpace(*in.PKPSince), s.deps.Timezone)
		if err != nil {
			fieldErrs["pkp_since"] = []string{"harus berupa tanggal dengan format YYYY-MM-DD"}
		} else {
			pkpSince = &parsed
		}
	}

	normNPWP, npwpErr := normalizeAndValidateNPWP(in.NPWP)
	if npwpErr != nil {
		var fe validator.FieldErrors
		if errors.As(npwpErr, &fe) {
			for k, v := range fe {
				fieldErrs[k] = v
			}
		} else {
			return CompanyView{}, npwpErr
		}
	}

	if len(fieldErrs) > 0 {
		return CompanyView{}, fieldErrs
	}

	scope := contextutil.ScopeFrom(ctx)
	existing, err := s.deps.Companies.GetByID(ctx, scope.CompanyID)
	if err != nil {
		return CompanyView{}, err
	}

	effectiveNPWP := existing.NPWP
	if normNPWP != nil {
		effectiveNPWP = normNPWP
	}

	if in.IsPKP {
		if effectiveNPWP == nil || *effectiveNPWP == "" {
			fieldErrs["npwp"] = []string{"wajib diisi saat mengaktifkan PKP"}
		}
		if pkpSince == nil {
			fieldErrs["pkp_since"] = []string{"wajib diisi saat mengaktifkan PKP"}
		}
		if len(fieldErrs) > 0 {
			return CompanyView{}, fieldErrs
		}

		locked, err := s.isTaxLocked(ctx, existing.ID)
		if err != nil {
			return CompanyView{}, err
		}
		if locked {
			return CompanyView{}, domain.ErrTaxNotConfigured
		}
	}

	if in.Version != existing.Version {
		return CompanyView{}, domain.ErrConflictStale
	}

	updated := existing
	updated.IsPKP = in.IsPKP
	updated.PKPSince = pkpSince
	updated.NPWP = effectiveNPWP
	updated.Version = in.Version
	updated.UpdatedAt = s.now()
	if scope.UserID != "" {
		uid := scope.UserID
		updated.UpdatedBy = &uid
	}

	if err := s.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		if err := s.deps.Companies.Update(txCtx, updated); err != nil {
			return err
		}
		return s.deps.Audit.Record(txCtx, audit.Entry{
			Action:     "org.company_tax.update",
			EntityType: "org.company",
			EntityID:   existing.ID,
			Before:     taxAuditSnapshot(existing),
			After:      taxAuditSnapshot(updated),
		})
	}); err != nil {
		return CompanyView{}, err
	}

	updated.Version = existing.Version + 1
	return s.toCompanyView(ctx, updated)
}

// ListLocations returns all locations for the caller's company.
func (s *Service) ListLocations(ctx context.Context) ([]domain.Location, error) {
	scope := contextutil.ScopeFrom(ctx)
	return s.deps.Locations.List(ctx, scope.CompanyID, "", "")
}

// GetLocation returns a single location by ID within the caller's company.
func (s *Service) GetLocation(ctx context.Context, id string) (domain.Location, error) {
	if _, err := idgen.Parse(id); err != nil {
		return domain.Location{}, domain.ErrLocationNotFound
	}
	scope := contextutil.ScopeFrom(ctx)
	return s.deps.Locations.GetByID(ctx, scope.CompanyID, id)
}

// UpdateLocation updates a location's editable fields with optimistic concurrency and audit logging.
func (s *Service) UpdateLocation(ctx context.Context, id string, in UpdateLocationInput) (domain.Location, error) {
	if !locationCodePattern.MatchString(in.Code) {
		return domain.Location{}, validator.FieldErrors{
			"code": {"harus berupa 2 sampai 10 huruf besar atau angka"},
		}
	}
	if _, err := idgen.Parse(id); err != nil {
		return domain.Location{}, domain.ErrLocationNotFound
	}

	scope := contextutil.ScopeFrom(ctx)
	existing, err := s.deps.Locations.GetByID(ctx, scope.CompanyID, id)
	if err != nil {
		return domain.Location{}, err
	}

	if in.Version != existing.Version {
		return domain.Location{}, domain.ErrConflictStale
	}

	updated := existing
	updated.Code = in.Code
	updated.Name = in.Name
	updated.Address = in.Address
	updated.City = in.City
	updated.PostalCode = in.PostalCode
	updated.Phone = in.Phone
	updated.Version = in.Version
	updated.UpdatedAt = s.now()
	if scope.UserID != "" {
		uid := scope.UserID
		updated.UpdatedBy = &uid
	}

	if err := s.deps.Tx.Execute(ctx, func(txCtx context.Context) error {
		if err := s.deps.Locations.Update(txCtx, updated); err != nil {
			return err
		}
		return s.deps.Audit.Record(txCtx, audit.Entry{
			Action:     "org.location.update",
			EntityType: "org.location",
			EntityID:   existing.ID,
			Before:     locationAuditSnapshot(existing),
			After:      locationAuditSnapshot(updated),
		})
	}); err != nil {
		return domain.Location{}, err
	}

	updated.Version = existing.Version + 1
	return updated, nil
}

// LookupLocations returns active locations for the caller's company, optionally filtered by type and search.
func (s *Service) LookupLocations(ctx context.Context, locType, search string) ([]domain.LocationSummary, error) {
	if locType != "" && locType != domain.LocationTypeWarehouse && locType != domain.LocationTypeOutlet {
		return nil, validator.FieldErrors{
			"type": {"harus salah satu dari: warehouse outlet"},
		}
	}

	scope := contextutil.ScopeFrom(ctx)
	items, err := s.deps.LocationReader.ListActive(ctx, scope.CompanyID, locType)
	if err != nil {
		return nil, err
	}

	q := strings.ToLower(strings.TrimSpace(search))
	if q == "" {
		return items, nil
	}

	filtered := make([]domain.LocationSummary, 0, len(items))
	for _, item := range items {
		if strings.Contains(strings.ToLower(item.Code), q) || strings.Contains(strings.ToLower(item.Name), q) {
			filtered = append(filtered, item)
		}
	}
	return filtered, nil
}

func (s *Service) toCompanyView(ctx context.Context, c domain.Company) (CompanyView, error) {
	locked, err := s.isTaxLocked(ctx, c.ID)
	if err != nil {
		return CompanyView{}, err
	}
	return CompanyView{
		Company: c,
		Tax: TaxView{
			IsPKP:    c.IsPKP,
			PKPSince: c.PKPSince,
			Locked:   locked,
		},
		Timezone: s.deps.Timezone.String(),
		Currency: currencyIDR,
	}, nil
}

func (s *Service) isTaxLocked(ctx context.Context, companyID string) (bool, error) {
	if s.deps.TaxReady == nil {
		return true, nil
	}
	ready, err := s.deps.TaxReady(ctx, companyID)
	if err != nil {
		return false, err
	}
	return !ready, nil
}

func normalizeAndValidateNPWP(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	cleaned := npwpStripper.Replace(strings.TrimSpace(*raw))
	if cleaned == "" {
		return nil, nil
	}
	if !npwpPattern.MatchString(cleaned) {
		return nil, validator.FieldErrors{
			"npwp": {"harus berupa 15 atau 16 digit angka"},
		}
	}
	return &cleaned, nil
}

func sameStringPtr(a, b *string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

type companyAudit struct {
	Name       string  `json:"name"`
	LegalName  *string `json:"legal_name"`
	Address    *string `json:"address"`
	City       *string `json:"city"`
	PostalCode *string `json:"postal_code"`
	Phone      *string `json:"phone"`
	Email      *string `json:"email"`
	NPWP       *string `json:"npwp"`
}

func companyAuditSnapshot(c domain.Company) companyAudit {
	return companyAudit{
		Name:       c.Name,
		LegalName:  c.LegalName,
		Address:    c.Address,
		City:       c.City,
		PostalCode: c.PostalCode,
		Phone:      c.Phone,
		Email:      c.Email,
		NPWP:       c.NPWP,
	}
}

type taxAudit struct {
	IsPKP    bool    `json:"is_pkp"`
	PKPSince *string `json:"pkp_since"`
	NPWP     *string `json:"npwp"`
}

func taxAuditSnapshot(c domain.Company) taxAudit {
	var since *string
	if c.PKPSince != nil {
		s := c.PKPSince.Format(time.DateOnly)
		since = &s
	}
	return taxAudit{
		IsPKP:    c.IsPKP,
		PKPSince: since,
		NPWP:     c.NPWP,
	}
}

type locationAudit struct {
	Code       string  `json:"code"`
	Name       string  `json:"name"`
	Address    *string `json:"address"`
	City       *string `json:"city"`
	PostalCode *string `json:"postal_code"`
	Phone      *string `json:"phone"`
}

func locationAuditSnapshot(l domain.Location) locationAudit {
	return locationAudit{
		Code:       l.Code,
		Name:       l.Name,
		Address:    l.Address,
		City:       l.City,
		PostalCode: l.PostalCode,
		Phone:      l.Phone,
	}
}
