package infrastructure

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
)

type companyModel struct {
	ID         string     `gorm:"column:id;primaryKey"`
	Name       string     `gorm:"column:name"`
	LegalName  *string    `gorm:"column:legal_name"`
	Address    *string    `gorm:"column:address"`
	City       *string    `gorm:"column:city"`
	PostalCode *string    `gorm:"column:postal_code"`
	Phone      *string    `gorm:"column:phone"`
	Email      *string    `gorm:"column:email"`
	NPWP       *string    `gorm:"column:npwp"`
	IsPKP      bool       `gorm:"column:is_pkp"`
	PKPSince   *time.Time `gorm:"column:pkp_since"`
	Version    int        `gorm:"column:version"`
	CreatedAt  time.Time  `gorm:"column:created_at"`
	UpdatedAt  time.Time  `gorm:"column:updated_at"`
	UpdatedBy  *string    `gorm:"column:updated_by"`
}

func (companyModel) TableName() string { return "org.companies" }

func (m companyModel) toDomain() domain.Company {
	return domain.Company{
		ID:         m.ID,
		Name:       m.Name,
		LegalName:  m.LegalName,
		Address:    m.Address,
		City:       m.City,
		PostalCode: m.PostalCode,
		Phone:      m.Phone,
		Email:      m.Email,
		NPWP:       m.NPWP,
		IsPKP:      m.IsPKP,
		PKPSince:   m.PKPSince,
		Version:    m.Version,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
		UpdatedBy:  m.UpdatedBy,
	}
}

func companyModelFromDomain(c domain.Company) companyModel {
	return companyModel{
		ID:         c.ID,
		Name:       c.Name,
		LegalName:  c.LegalName,
		Address:    c.Address,
		City:       c.City,
		PostalCode: c.PostalCode,
		Phone:      c.Phone,
		Email:      c.Email,
		NPWP:       c.NPWP,
		IsPKP:      c.IsPKP,
		PKPSince:   c.PKPSince,
		Version:    c.Version,
		CreatedAt:  c.CreatedAt,
		UpdatedAt:  c.UpdatedAt,
		UpdatedBy:  c.UpdatedBy,
	}
}

type companyRepository struct {
	db *gorm.DB
}

// NewCompanyRepository creates a GORM-backed domain.CompanyRepository.
func NewCompanyRepository(db *gorm.DB) domain.CompanyRepository {
	return &companyRepository{db: db}
}

func (r *companyRepository) GetDefault(ctx context.Context) (domain.Company, error) {
	var m companyModel
	err := dbWithContext(ctx, r.db).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Company{}, domain.ErrCompanyNotFound
	}
	if err != nil {
		return domain.Company{}, err
	}
	return m.toDomain(), nil
}

func (r *companyRepository) GetByID(ctx context.Context, id string) (domain.Company, error) {
	var m companyModel
	err := dbWithContext(ctx, r.db).Where("id = ?", id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Company{}, domain.ErrCompanyNotFound
	}
	if err != nil {
		return domain.Company{}, err
	}
	return m.toDomain(), nil
}

func (r *companyRepository) Create(ctx context.Context, c domain.Company) error {
	m := companyModelFromDomain(c)
	return dbWithContext(ctx, r.db).Create(&m).Error
}

func (r *companyRepository) Update(ctx context.Context, c domain.Company) error {
	res := dbWithContext(ctx, r.db).
		Model(&companyModel{}).
		Where("id = ? AND version = ?", c.ID, c.Version).
		Updates(map[string]any{
			"name":        c.Name,
			"legal_name":  c.LegalName,
			"address":     c.Address,
			"city":        c.City,
			"postal_code": c.PostalCode,
			"phone":       c.Phone,
			"email":       c.Email,
			"npwp":        c.NPWP,
			"is_pkp":      c.IsPKP,
			"pkp_since":   c.PKPSince,
			"version":     gorm.Expr("version + 1"),
			"updated_at":  c.UpdatedAt,
			"updated_by":  c.UpdatedBy,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		var count int64
		if err := dbWithContext(ctx, r.db).Model(&companyModel{}).Where("id = ?", c.ID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return domain.ErrCompanyNotFound
		}
		return domain.ErrConflictStale
	}
	return nil
}
