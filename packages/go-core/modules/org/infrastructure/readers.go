package infrastructure

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/ptr"
)

type companyReader struct {
	db  *gorm.DB
	loc *time.Location
}

// NewCompanyReader creates a GORM-backed domain.CompanyReader.
func NewCompanyReader(db *gorm.DB, loc *time.Location) domain.CompanyReader {
	if loc == nil {
		loc = time.UTC
	}
	return &companyReader{db: db, loc: loc}
}

func (r *companyReader) Default(ctx context.Context) (domain.CompanyProfile, error) {
	var m companyModel
	err := dbWithContext(ctx, r.db).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.CompanyProfile{}, domain.ErrCompanyNotFound
	}
	if err != nil {
		return domain.CompanyProfile{}, err
	}
	return companyProfileFromModel(m), nil
}

func (r *companyReader) Get(ctx context.Context, companyID string) (domain.CompanyProfile, error) {
	var m companyModel
	err := dbWithContext(ctx, r.db).Where("id = ?", companyID).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.CompanyProfile{}, domain.ErrCompanyNotFound
	}
	if err != nil {
		return domain.CompanyProfile{}, err
	}
	return companyProfileFromModel(m), nil
}

func (r *companyReader) TaxStatus(ctx context.Context, companyID string) (domain.TaxStatus, error) {
	var m companyModel
	err := dbWithContext(ctx, r.db).
		Select("is_pkp, pkp_since").
		Where("id = ?", companyID).
		First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.TaxStatus{}, domain.ErrCompanyNotFound
	}
	if err != nil {
		return domain.TaxStatus{}, err
	}
	var pkpSince *time.Time
	if m.PKPSince != nil {
		t := time.Date(m.PKPSince.Year(), m.PKPSince.Month(), m.PKPSince.Day(), 0, 0, 0, 0, r.loc)
		pkpSince = &t
	}
	return domain.TaxStatus{
		IsPKP:    m.IsPKP,
		PKPSince: pkpSince,
	}, nil
}

func companyProfileFromModel(m companyModel) domain.CompanyProfile {
	return domain.CompanyProfile{
		ID:         m.ID,
		Name:       m.Name,
		LegalName:  ptr.Val(m.LegalName),
		Address:    ptr.Val(m.Address),
		City:       ptr.Val(m.City),
		PostalCode: ptr.Val(m.PostalCode),
		Phone:      ptr.Val(m.Phone),
		Email:      ptr.Val(m.Email),
		NPWP:       ptr.Val(m.NPWP),
	}
}

type locationReader struct {
	db *gorm.DB
}

// NewLocationReader creates a GORM-backed domain.LocationReader.
func NewLocationReader(db *gorm.DB) domain.LocationReader {
	return &locationReader{db: db}
}

func (r *locationReader) Get(ctx context.Context, companyID, locationID string) (domain.LocationSummary, error) {
	var m locationModel
	err := dbWithContext(ctx, r.db).Where("company_id = ? AND id = ?", companyID, locationID).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.LocationSummary{}, domain.ErrLocationNotFound
	}
	if err != nil {
		return domain.LocationSummary{}, err
	}
	return locationSummaryFromModel(m), nil
}

func (r *locationReader) GetByIDs(ctx context.Context, companyID string, ids []string) ([]domain.LocationSummary, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var models []locationModel
	if err := dbWithContext(ctx, r.db).Where("company_id = ? AND id IN ?", companyID, ids).Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.LocationSummary, 0, len(models))
	for _, m := range models {
		out = append(out, locationSummaryFromModel(m))
	}
	return out, nil
}

func (r *locationReader) ListActive(ctx context.Context, companyID, locationType string) ([]domain.LocationSummary, error) {
	q := dbWithContext(ctx, r.db).Where("company_id = ? AND status = ?", companyID, domain.LocationStatusActive)
	if locationType != "" {
		q = q.Where("type = ?", locationType)
	}
	var models []locationModel
	if err := q.Order("name ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.LocationSummary, 0, len(models))
	for _, m := range models {
		out = append(out, locationSummaryFromModel(m))
	}
	return out, nil
}

func locationSummaryFromModel(m locationModel) domain.LocationSummary {
	return domain.LocationSummary{
		ID:         m.ID,
		CompanyID:  m.CompanyID,
		Type:       m.Type,
		Code:       m.Code,
		Name:       m.Name,
		Address:    ptr.Val(m.Address),
		City:       ptr.Val(m.City),
		PostalCode: ptr.Val(m.PostalCode),
		Phone:      ptr.Val(m.Phone),
		Status:     m.Status,
	}
}

type userReader struct {
	db *gorm.DB
}

// NewUserReader creates a GORM-backed domain.UserReader.
func NewUserReader(db *gorm.DB) domain.UserReader {
	return &userReader{db: db}
}

func (r *userReader) GetByIDs(ctx context.Context, companyID string, ids []string) ([]domain.UserSummary, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var models []userModel
	if err := dbWithContext(ctx, r.db).
		Select("id, name, username, status").
		Where("company_id = ? AND id IN ?", companyID, ids).
		Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.UserSummary, 0, len(models))
	for _, m := range models {
		out = append(out, domain.UserSummary{
			ID:       m.ID,
			Name:     m.Name,
			Username: m.Username,
			Active:   m.Status == domain.UserStatusActive,
		})
	}
	return out, nil
}
