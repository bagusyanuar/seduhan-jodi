package infrastructure

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
)

type locationModel struct {
	ID         string    `gorm:"column:id;primaryKey"`
	CompanyID  string    `gorm:"column:company_id"`
	Type       string    `gorm:"column:type"`
	Code       string    `gorm:"column:code"`
	Name       string    `gorm:"column:name"`
	Address    *string   `gorm:"column:address"`
	City       *string   `gorm:"column:city"`
	PostalCode *string   `gorm:"column:postal_code"`
	Phone      *string   `gorm:"column:phone"`
	Status     string    `gorm:"column:status"`
	Version    int       `gorm:"column:version"`
	CreatedAt  time.Time `gorm:"column:created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at"`
	UpdatedBy  *string   `gorm:"column:updated_by"`
}

func (locationModel) TableName() string { return "org.locations" }

func (m locationModel) toDomain() domain.Location {
	return domain.Location{
		ID:         m.ID,
		CompanyID:  m.CompanyID,
		Type:       m.Type,
		Code:       m.Code,
		Name:       m.Name,
		Address:    m.Address,
		City:       m.City,
		PostalCode: m.PostalCode,
		Phone:      m.Phone,
		Status:     m.Status,
		Version:    m.Version,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
		UpdatedBy:  m.UpdatedBy,
	}
}

func locationModelFromDomain(l domain.Location) locationModel {
	return locationModel{
		ID:         l.ID,
		CompanyID:  l.CompanyID,
		Type:       l.Type,
		Code:       l.Code,
		Name:       l.Name,
		Address:    l.Address,
		City:       l.City,
		PostalCode: l.PostalCode,
		Phone:      l.Phone,
		Status:     l.Status,
		Version:    l.Version,
		CreatedAt:  l.CreatedAt,
		UpdatedAt:  l.UpdatedAt,
		UpdatedBy:  l.UpdatedBy,
	}
}

type locationRepository struct {
	db *gorm.DB
}

// NewLocationRepository creates a GORM-backed domain.LocationRepository.
func NewLocationRepository(db *gorm.DB) domain.LocationRepository {
	return &locationRepository{db: db}
}

func (r *locationRepository) GetByID(ctx context.Context, companyID, id string) (domain.Location, error) {
	var m locationModel
	err := dbWithContext(ctx, r.db).Where("company_id = ? AND id = ?", companyID, id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Location{}, domain.ErrLocationNotFound
	}
	if err != nil {
		return domain.Location{}, err
	}
	return m.toDomain(), nil
}

func (r *locationRepository) GetByIDs(ctx context.Context, companyID string, ids []string) ([]domain.Location, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var models []locationModel
	if err := dbWithContext(ctx, r.db).Where("company_id = ? AND id IN ?", companyID, ids).Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.Location, 0, len(models))
	for _, m := range models {
		out = append(out, m.toDomain())
	}
	return out, nil
}

func (r *locationRepository) List(ctx context.Context, companyID, locType, status string) ([]domain.Location, error) {
	q := dbWithContext(ctx, r.db).Where("company_id = ?", companyID)
	if locType != "" {
		q = q.Where("type = ?", locType)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}
	var models []locationModel
	if err := q.Order("name ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.Location, 0, len(models))
	for _, m := range models {
		out = append(out, m.toDomain())
	}
	return out, nil
}

func (r *locationRepository) Create(ctx context.Context, l domain.Location) error {
	m := locationModelFromDomain(l)
	if err := dbWithContext(ctx, r.db).Create(&m).Error; err != nil {
		return mapUniqueViolation(err)
	}
	return nil
}

func (r *locationRepository) Update(ctx context.Context, l domain.Location) error {
	res := dbWithContext(ctx, r.db).
		Model(&locationModel{}).
		Where("company_id = ? AND id = ? AND version = ?", l.CompanyID, l.ID, l.Version).
		Updates(map[string]any{
			"code":        l.Code,
			"name":        l.Name,
			"address":     l.Address,
			"city":        l.City,
			"postal_code": l.PostalCode,
			"phone":       l.Phone,
			"status":      l.Status,
			"version":     gorm.Expr("version + 1"),
			"updated_at":  l.UpdatedAt,
			"updated_by":  l.UpdatedBy,
		})
	if res.Error != nil {
		return mapUniqueViolation(res.Error)
	}
	if res.RowsAffected == 0 {
		var count int64
		if err := dbWithContext(ctx, r.db).Model(&locationModel{}).Where("company_id = ? AND id = ?", l.CompanyID, l.ID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return domain.ErrLocationNotFound
		}
		return domain.ErrConflictStale
	}
	return nil
}
