package company_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/usecase/company"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/ptr"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/validator"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
)

type stubTx struct{}

func (stubTx) Execute(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}

type stubAudit struct {
	entries []audit.Entry
}

func (a *stubAudit) Record(_ context.Context, e audit.Entry) error {
	a.entries = append(a.entries, e)
	return nil
}

type memCompanyRepo struct {
	company domain.Company
	err     error
}

func (r *memCompanyRepo) GetDefault(context.Context) (domain.Company, error) {
	return r.company, r.err
}

func (r *memCompanyRepo) GetByID(_ context.Context, id string) (domain.Company, error) {
	if r.err != nil {
		return domain.Company{}, r.err
	}
	if r.company.ID != id {
		return domain.Company{}, domain.ErrCompanyNotFound
	}
	return r.company, nil
}

func (r *memCompanyRepo) Create(_ context.Context, c domain.Company) error {
	r.company = c
	return nil
}

func (r *memCompanyRepo) Update(_ context.Context, c domain.Company) error {
	if r.err != nil {
		return r.err
	}
	if r.company.ID != c.ID {
		return domain.ErrCompanyNotFound
	}
	if r.company.Version != c.Version {
		return domain.ErrConflictStale
	}
	c.Version++
	r.company = c
	return nil
}

type memLocationRepo struct {
	items       map[string]domain.Location
	codeTakenID string
}

func (r *memLocationRepo) GetByID(_ context.Context, companyID, id string) (domain.Location, error) {
	l, ok := r.items[id]
	if !ok || l.CompanyID != companyID {
		return domain.Location{}, domain.ErrLocationNotFound
	}
	return l, nil
}

func (r *memLocationRepo) GetByIDs(_ context.Context, companyID string, ids []string) ([]domain.Location, error) {
	var out []domain.Location
	for _, id := range ids {
		if l, ok := r.items[id]; ok && l.CompanyID == companyID {
			out = append(out, l)
		}
	}
	return out, nil
}

func (r *memLocationRepo) List(_ context.Context, companyID, locType, status string) ([]domain.Location, error) {
	var out []domain.Location
	for _, l := range r.items {
		if l.CompanyID != companyID {
			continue
		}
		if locType != "" && l.Type != locType {
			continue
		}
		if status != "" && l.Status != status {
			continue
		}
		out = append(out, l)
	}
	return out, nil
}

func (r *memLocationRepo) Create(_ context.Context, l domain.Location) error {
	r.items[l.ID] = l
	return nil
}

func (r *memLocationRepo) Update(_ context.Context, l domain.Location) error {
	if r.codeTakenID != "" && r.codeTakenID != l.ID {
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

type memLocationReader struct {
	items []domain.LocationSummary
}

func (r *memLocationReader) Get(_ context.Context, companyID, locationID string) (domain.LocationSummary, error) {
	for _, it := range r.items {
		if it.CompanyID == companyID && it.ID == locationID {
			return it, nil
		}
	}
	return domain.LocationSummary{}, domain.ErrLocationNotFound
}

func (r *memLocationReader) GetByIDs(_ context.Context, companyID string, ids []string) ([]domain.LocationSummary, error) {
	return nil, nil
}

func (r *memLocationReader) ListActive(_ context.Context, companyID, locationType string) ([]domain.LocationSummary, error) {
	var out []domain.LocationSummary
	for _, it := range r.items {
		if it.CompanyID != companyID || it.Status != domain.LocationStatusActive {
			continue
		}
		if locationType != "" && it.Type != locationType {
			continue
		}
		out = append(out, it)
	}
	return out, nil
}

func testCtx(companyID, userID string) context.Context {
	return contextutil.WithScope(context.Background(), contextutil.Scope{
		CompanyID: companyID,
		UserID:    userID,
	})
}

func jakartaLoc(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Asia/Jakarta")
	require.NoError(t, err)
	return loc
}

func TestGetCompany_TaxLockAndReadOnlyFields_BRWRHOFCCMP003(t *testing.T) {
	t.Parallel()

	comp := domain.NewCompany("Yuli", time.Now().UTC())
	userID := idgen.New()
	ctx := testCtx(comp.ID, userID)

	t.Run("locked when TaxReady is nil", func(t *testing.T) {
		t.Parallel()
		svc := company.NewService(company.Deps{
			Companies: &memCompanyRepo{company: comp},
			Timezone:  jakartaLoc(t),
			TaxReady:  nil,
		})

		view, err := svc.GetCompany(ctx)
		require.NoError(t, err)
		assert.Equal(t, comp.ID, view.Company.ID)
		assert.True(t, view.Tax.Locked)
		assert.Equal(t, "Asia/Jakarta", view.Timezone)
		assert.Equal(t, "IDR", view.Currency)
		assert.Equal(t, 1, view.Company.Version)
	})

	t.Run("locked when TaxReady returns false", func(t *testing.T) {
		t.Parallel()
		svc := company.NewService(company.Deps{
			Companies: &memCompanyRepo{company: comp},
			Timezone:  jakartaLoc(t),
			TaxReady:  func(context.Context, string) (bool, error) { return false, nil },
		})

		view, err := svc.GetCompany(ctx)
		require.NoError(t, err)
		assert.True(t, view.Tax.Locked)
	})

	t.Run("unlocked when TaxReady returns true", func(t *testing.T) {
		t.Parallel()
		svc := company.NewService(company.Deps{
			Companies: &memCompanyRepo{company: comp},
			Timezone:  jakartaLoc(t),
			TaxReady:  func(context.Context, string) (bool, error) { return true, nil },
		})

		view, err := svc.GetCompany(ctx)
		require.NoError(t, err)
		assert.False(t, view.Tax.Locked)
	})
}

func TestUpdateProfile_NPWPNormalized_BRWRHOFCCMP002(t *testing.T) {
	t.Parallel()

	comp := domain.NewCompany("Yuli", time.Now().UTC())
	repo := &memCompanyRepo{company: comp}
	aud := &stubAudit{}
	svc := company.NewService(company.Deps{
		Tx:        stubTx{},
		Audit:     aud,
		Companies: repo,
		Timezone:  jakartaLoc(t),
	})
	ctx := testCtx(comp.ID, idgen.New())

	view, err := svc.UpdateProfile(ctx, company.UpdateProfileInput{
		Name:      "Yuli Distributor",
		LegalName: ptr.Ptr("PT Yuli Jaya"),
		NPWP:      ptr.Ptr("01.234.567.8-901.000"),
		Version:   1,
	})
	require.NoError(t, err)
	require.NotNil(t, view.Company.NPWP)
	assert.Equal(t, "012345678901000", *view.Company.NPWP)
	assert.Equal(t, 2, view.Company.Version)
	require.Len(t, aud.entries, 1)
	assert.Equal(t, "org.company.update", aud.entries[0].Action)

	view, err = svc.UpdateProfile(ctx, company.UpdateProfileInput{
		Name:    "Yuli Distributor",
		NPWP:    ptr.Ptr("0123.4567.8901.2345"),
		Version: 2,
	})
	require.NoError(t, err)
	require.NotNil(t, view.Company.NPWP)
	assert.Equal(t, "0123456789012345", *view.Company.NPWP)
	assert.Equal(t, 3, view.Company.Version)
}

func TestUpdateProfile_RejectsInvalidNPWP_BRWRHOFCCMP002(t *testing.T) {
	t.Parallel()

	comp := domain.NewCompany("Yuli", time.Now().UTC())
	svc := company.NewService(company.Deps{
		Companies: &memCompanyRepo{company: comp},
	})
	ctx := testCtx(comp.ID, idgen.New())

	for _, bad := range []string{"abc", "12345678901234", "12345678901234567"} {
		_, err := svc.UpdateProfile(ctx, company.UpdateProfileInput{
			Name:    "Yuli",
			NPWP:    ptr.Ptr(bad),
			Version: 1,
		})
		var fe validator.FieldErrors
		require.True(t, errors.As(err, &fe), "expected validation error for %q", bad)
		assert.Contains(t, fe, "npwp")
	}
}

func TestUpdateProfile_RefusesNPWPChangeWhenPKPActive_BRWRHOFCCMP002(t *testing.T) {
	t.Parallel()

	comp := domain.NewCompany("Yuli", time.Now().UTC())
	comp.NPWP = ptr.Ptr("012345678901000")
	comp.IsPKP = true
	since := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	comp.PKPSince = &since

	repo := &memCompanyRepo{company: comp}
	aud := &stubAudit{}
	svc := company.NewService(company.Deps{
		Tx:        stubTx{},
		Audit:     aud,
		Companies: repo,
	})
	ctx := testCtx(comp.ID, idgen.New())

	// Changing NPWP is forbidden
	_, err := svc.UpdateProfile(ctx, company.UpdateProfileInput{
		Name:    "Yuli",
		NPWP:    ptr.Ptr("999999999999999"),
		Version: 1,
	})
	assert.ErrorIs(t, err, company.ErrNPWPChangeForbidden)

	// Keeping the same NPWP (even formatted) succeeds
	view, err := svc.UpdateProfile(ctx, company.UpdateProfileInput{
		Name:    "Yuli Updated",
		NPWP:    ptr.Ptr("01.234.567.8-901.000"),
		Version: 1,
	})
	require.NoError(t, err)
	assert.Equal(t, "Yuli Updated", view.Company.Name)
}

func TestUpdateProfile_RefusesStaleVersion(t *testing.T) {
	t.Parallel()

	comp := domain.NewCompany("Yuli", time.Now().UTC())
	comp.Version = 3
	svc := company.NewService(company.Deps{
		Companies: &memCompanyRepo{company: comp},
	})
	ctx := testCtx(comp.ID, idgen.New())

	_, err := svc.UpdateProfile(ctx, company.UpdateProfileInput{
		Name:    "Yuli",
		Version: 2,
	})
	assert.ErrorIs(t, err, domain.ErrConflictStale)
}

func TestUpdateTax_EnableWithoutNPWP_BRWRHOFCCMP003(t *testing.T) {
	t.Parallel()

	comp := domain.NewCompany("Yuli", time.Now().UTC())
	svc := company.NewService(company.Deps{
		Companies: &memCompanyRepo{company: comp},
		Timezone:  jakartaLoc(t),
		TaxReady:  func(context.Context, string) (bool, error) { return true, nil },
	})
	ctx := testCtx(comp.ID, idgen.New())

	_, err := svc.UpdateTax(ctx, company.UpdateTaxInput{
		IsPKP:   true,
		Version: 1,
	})
	var fe validator.FieldErrors
	require.True(t, errors.As(err, &fe))
	assert.Contains(t, fe, "npwp")
	assert.Contains(t, fe, "pkp_since")
}

func TestUpdateTax_EnableWhenTaxNotReady_BRWRHOFCCMP003(t *testing.T) {
	t.Parallel()

	comp := domain.NewCompany("Yuli", time.Now().UTC())
	comp.NPWP = ptr.Ptr("012345678901000")
	svc := company.NewService(company.Deps{
		Companies: &memCompanyRepo{company: comp},
		Timezone:  jakartaLoc(t),
		TaxReady:  nil,
	})
	ctx := testCtx(comp.ID, idgen.New())

	_, err := svc.UpdateTax(ctx, company.UpdateTaxInput{
		IsPKP:    true,
		PKPSince: ptr.Ptr("2027-03-01"),
		Version:  1,
	})
	assert.ErrorIs(t, err, domain.ErrTaxNotConfigured)
}

func TestUpdateTax_EnableWithValidFields_BRWRHOFCCMP003(t *testing.T) {
	t.Parallel()

	comp := domain.NewCompany("Yuli", time.Now().UTC())
	repo := &memCompanyRepo{company: comp}
	aud := &stubAudit{}
	svc := company.NewService(company.Deps{
		Tx:        stubTx{},
		Audit:     aud,
		Companies: repo,
		Timezone:  jakartaLoc(t),
		TaxReady:  func(context.Context, string) (bool, error) { return true, nil },
	})
	ctx := testCtx(comp.ID, idgen.New())

	view, err := svc.UpdateTax(ctx, company.UpdateTaxInput{
		IsPKP:    true,
		PKPSince: ptr.Ptr("2027-03-01"),
		NPWP:     ptr.Ptr("01.234.567.8-901.000"),
		Version:  1,
	})
	require.NoError(t, err)
	assert.True(t, view.Tax.IsPKP)
	assert.False(t, view.Tax.Locked)
	require.NotNil(t, view.Tax.PKPSince)
	assert.Equal(t, "2027-03-01", view.Tax.PKPSince.Format(time.DateOnly))
	assert.Equal(t, 2, view.Company.Version)
	require.Len(t, aud.entries, 1)
	assert.Equal(t, "org.company_tax.update", aud.entries[0].Action)
}

func TestUpdateTax_DisableWhenTaxNotReady_BRWRHOFCCMP003(t *testing.T) {
	t.Parallel()

	comp := domain.NewCompany("Yuli", time.Now().UTC())
	comp.IsPKP = true
	comp.NPWP = ptr.Ptr("012345678901000")
	since := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	comp.PKPSince = &since

	repo := &memCompanyRepo{company: comp}
	aud := &stubAudit{}
	svc := company.NewService(company.Deps{
		Tx:        stubTx{},
		Audit:     aud,
		Companies: repo,
		Timezone:  jakartaLoc(t),
		TaxReady:  nil,
	})
	ctx := testCtx(comp.ID, idgen.New())

	view, err := svc.UpdateTax(ctx, company.UpdateTaxInput{
		IsPKP:   false,
		Version: 1,
	})
	require.NoError(t, err)
	assert.False(t, view.Tax.IsPKP)
	assert.Nil(t, view.Tax.PKPSince)
	assert.True(t, view.Tax.Locked)
}

func TestUpdateTax_RefusesStaleVersion(t *testing.T) {
	t.Parallel()

	comp := domain.NewCompany("Yuli", time.Now().UTC())
	comp.Version = 3
	svc := company.NewService(company.Deps{
		Companies: &memCompanyRepo{company: comp},
		Timezone:  jakartaLoc(t),
		TaxReady:  func(context.Context, string) (bool, error) { return true, nil },
	})
	ctx := testCtx(comp.ID, idgen.New())

	_, err := svc.UpdateTax(ctx, company.UpdateTaxInput{
		IsPKP:    true,
		PKPSince: ptr.Ptr("2027-03-01"),
		NPWP:     ptr.Ptr("01.234.567.8-901.000"),
		Version:  2,
	})
	assert.ErrorIs(t, err, domain.ErrConflictStale)
}

func TestUpdateLocation_PreservesTypeAndStatus_BRWRHOFCCMP001(t *testing.T) {
	t.Parallel()

	companyID := idgen.New()
	loc := domain.NewLocation(companyID, domain.LocationTypeWarehouse, "GDG", "Gudang Utama", time.Now().UTC())
	repo := &memLocationRepo{
		items: map[string]domain.Location{loc.ID: loc},
	}
	aud := &stubAudit{}
	svc := company.NewService(company.Deps{
		Tx:        stubTx{},
		Audit:     aud,
		Locations: repo,
	})
	ctx := testCtx(companyID, idgen.New())

	updated, err := svc.UpdateLocation(ctx, loc.ID, company.UpdateLocationInput{
		Code:    "GDG01",
		Name:    "Gudang Baru",
		City:    ptr.Ptr("Surabaya"),
		Version: 1,
	})
	require.NoError(t, err)
	assert.Equal(t, domain.LocationTypeWarehouse, updated.Type)
	assert.Equal(t, domain.LocationStatusActive, updated.Status)
	assert.Equal(t, "GDG01", updated.Code)
	assert.Equal(t, "Gudang Baru", updated.Name)
	assert.Equal(t, 2, updated.Version)
	require.Len(t, aud.entries, 1)
	assert.Equal(t, "org.location.update", aud.entries[0].Action)

	_, err = svc.UpdateLocation(ctx, loc.ID, company.UpdateLocationInput{
		Code:    "GDG02",
		Name:    "Gudang",
		Version: 1,
	})
	assert.ErrorIs(t, err, domain.ErrConflictStale)
}

func TestUpdateLocation_RejectsInvalidCode_BRWRHOFCCMP001(t *testing.T) {
	t.Parallel()

	companyID := idgen.New()
	loc := domain.NewLocation(companyID, domain.LocationTypeWarehouse, "GDG", "Gudang Utama", time.Now().UTC())
	svc := company.NewService(company.Deps{
		Locations: &memLocationRepo{
			items: map[string]domain.Location{loc.ID: loc},
		},
	})
	ctx := testCtx(companyID, idgen.New())

	_, err := svc.UpdateLocation(ctx, loc.ID, company.UpdateLocationInput{
		Code:    "gdg-1",
		Name:    "Gudang",
		Version: 1,
	})
	var fe validator.FieldErrors
	require.True(t, errors.As(err, &fe))
	assert.Contains(t, fe, "code")
}

func TestLookupLocations_FiltersByTypeAndSearch(t *testing.T) {
	t.Parallel()

	companyID := idgen.New()
	reader := &memLocationReader{
		items: []domain.LocationSummary{
			{ID: idgen.New(), CompanyID: companyID, Type: domain.LocationTypeWarehouse, Code: "GDG", Name: "Gudang Utama", Status: domain.LocationStatusActive},
			{ID: idgen.New(), CompanyID: companyID, Type: domain.LocationTypeOutlet, Code: "OUT1", Name: "Cafe Pusat", Status: domain.LocationStatusActive},
		},
	}
	svc := company.NewService(company.Deps{
		LocationReader: reader,
	})
	ctx := testCtx(companyID, idgen.New())

	items, err := svc.LookupLocations(ctx, domain.LocationTypeWarehouse, "utama")
	require.NoError(t, err)
	require.Len(t, items, 1)
	assert.Equal(t, "GDG", items[0].Code)

	_, err = svc.LookupLocations(ctx, "invalid", "")
	var fe validator.FieldErrors
	require.True(t, errors.As(err, &fe))
	assert.Contains(t, fe, "type")
}
