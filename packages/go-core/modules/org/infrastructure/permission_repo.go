package infrastructure

import (
	"context"

	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
)

type permissionModel struct {
	Code           string  `gorm:"column:code;primaryKey"`
	Module         string  `gorm:"column:module"`
	GroupLabel     string  `gorm:"column:group_label"`
	Label          string  `gorm:"column:label"`
	Description    *string `gorm:"column:description"`
	SortOrder      int     `gorm:"column:sort_order"`
	OwnerOnlyGrant bool    `gorm:"column:owner_only_grant"`
}

func (permissionModel) TableName() string { return "org.permissions" }

func (m permissionModel) toDomain() domain.Permission {
	return domain.Permission{
		Code:           m.Code,
		Module:         m.Module,
		GroupLabel:     m.GroupLabel,
		Label:          m.Label,
		Description:    m.Description,
		SortOrder:      m.SortOrder,
		OwnerOnlyGrant: m.OwnerOnlyGrant,
	}
}

type permissionRepository struct {
	db *gorm.DB
}

// NewPermissionRepository creates a GORM-backed domain.PermissionRepository.
func NewPermissionRepository(db *gorm.DB) domain.PermissionRepository {
	return &permissionRepository{db: db}
}

func (r *permissionRepository) ListAll(ctx context.Context) ([]domain.Permission, error) {
	var models []permissionModel
	if err := dbWithContext(ctx, r.db).Order("sort_order ASC, code ASC").Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.Permission, 0, len(models))
	for _, m := range models {
		out = append(out, m.toDomain())
	}
	return out, nil
}

func (r *permissionRepository) ListByCodes(ctx context.Context, codes []string) ([]domain.Permission, error) {
	if len(codes) == 0 {
		return nil, nil
	}
	var models []permissionModel
	if err := dbWithContext(ctx, r.db).Where("code IN ?", codes).Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.Permission, 0, len(models))
	for _, m := range models {
		out = append(out, m.toDomain())
	}
	return out, nil
}

func (r *permissionRepository) CountAll(ctx context.Context) (int, error) {
	var count int64
	if err := dbWithContext(ctx, r.db).Model(&permissionModel{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return int(count), nil
}
