package infrastructure

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
)

type userModel struct {
	ID                 string     `gorm:"column:id;primaryKey"`
	CompanyID          string     `gorm:"column:company_id"`
	Name               string     `gorm:"column:name"`
	Username           string     `gorm:"column:username"`
	Email              *string    `gorm:"column:email"`
	Status             string     `gorm:"column:status"`
	MustChangePassword bool       `gorm:"column:must_change_password"`
	LastLoginAt        *time.Time `gorm:"column:last_login_at"`
	Version            int        `gorm:"column:version"`
	CreatedAt          time.Time  `gorm:"column:created_at"`
	UpdatedAt          time.Time  `gorm:"column:updated_at"`
	CreatedBy          *string    `gorm:"column:created_by"`
	UpdatedBy          *string    `gorm:"column:updated_by"`
}

func (userModel) TableName() string { return "org.users" }

func (m userModel) toDomain() domain.User {
	return domain.User{
		ID:                 m.ID,
		CompanyID:          m.CompanyID,
		Name:               m.Name,
		Username:           m.Username,
		Email:              m.Email,
		Status:             m.Status,
		MustChangePassword: m.MustChangePassword,
		LastLoginAt:        m.LastLoginAt,
		Version:            m.Version,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt,
		CreatedBy:          m.CreatedBy,
		UpdatedBy:          m.UpdatedBy,
	}
}

func userModelFromDomain(u domain.User) userModel {
	return userModel{
		ID:                 u.ID,
		CompanyID:          u.CompanyID,
		Name:               u.Name,
		Username:           u.Username,
		Email:              u.Email,
		Status:             u.Status,
		MustChangePassword: u.MustChangePassword,
		LastLoginAt:        u.LastLoginAt,
		Version:            u.Version,
		CreatedAt:          u.CreatedAt,
		UpdatedAt:          u.UpdatedAt,
		CreatedBy:          u.CreatedBy,
		UpdatedBy:          u.UpdatedBy,
	}
}

type userRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a GORM-backed domain.UserRepository.
func NewUserRepository(db *gorm.DB) domain.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) GetByID(ctx context.Context, companyID, id string) (domain.User, error) {
	var m userModel
	err := dbWithContext(ctx, r.db).Where("company_id = ? AND id = ?", companyID, id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return m.toDomain(), nil
}

func (r *userRepository) GetByIDs(ctx context.Context, companyID string, ids []string) ([]domain.User, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var models []userModel
	if err := dbWithContext(ctx, r.db).Where("company_id = ? AND id IN ?", companyID, ids).Find(&models).Error; err != nil {
		return nil, err
	}
	out := make([]domain.User, 0, len(models))
	for _, m := range models {
		out = append(out, m.toDomain())
	}
	return out, nil
}

func (r *userRepository) GetByUsername(ctx context.Context, companyID, username string) (domain.User, error) {
	var m userModel
	err := dbWithContext(ctx, r.db).
		Where("company_id = ? AND username = ?", companyID, domain.NormalizeUsername(username)).
		First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return m.toDomain(), nil
}

func (r *userRepository) GetByEmail(ctx context.Context, companyID, email string) (domain.User, error) {
	var m userModel
	err := dbWithContext(ctx, r.db).
		Where("company_id = ? AND email = ?", companyID, domain.NormalizeEmail(email)).
		First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return domain.User{}, err
	}
	return m.toDomain(), nil
}

var userSortColumns = map[string]string{
	"name":          "name",
	"username":      "username",
	"created_at":    "created_at",
	"last_login_at": "last_login_at",
}

func (r *userRepository) List(ctx context.Context, companyID string, filter domain.UserFilter, params domain.ListParams) ([]domain.User, int64, error) {
	q := dbWithContext(ctx, r.db).Model(&userModel{}).Where("company_id = ?", companyID)
	if filter.Status != "" {
		q = q.Where("status = ?", filter.Status)
	}
	if filter.RoleID != "" {
		q = q.Where("EXISTS (SELECT 1 FROM org.user_roles ur WHERE ur.company_id = ? AND ur.user_id = org.users.id AND ur.role_id = ?)", companyID, filter.RoleID)
	}
	if filter.Search != "" {
		like := "%" + escapeLike(domain.NormalizeIdentifier(filter.Search)) + "%"
		if filter.NameOnly {
			q = q.Where(`lower(name) LIKE ? ESCAPE '\'`, like)
		} else {
			q = q.Where(`(lower(name) LIKE ? ESCAPE '\' OR username LIKE ? ESCAPE '\' OR COALESCE(email, '') LIKE ? ESCAPE '\')`, like, like, like)
		}
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	col, ok := userSortColumns[params.SortBy]
	if !ok {
		col = "name"
	}
	desc := params.SortOrder == "desc" || params.SortOrder == "DESC"

	var models []userModel
	if err := q.Order(clause.OrderByColumn{Column: clause.Column{Name: col}, Desc: desc}).
		Order(clause.OrderByColumn{Column: clause.Column{Name: "id"}, Desc: desc}).
		Offset(params.Offset()).
		Limit(params.PerPage).
		Find(&models).Error; err != nil {
		return nil, 0, err
	}

	out := make([]domain.User, 0, len(models))
	for _, m := range models {
		out = append(out, m.toDomain())
	}
	return out, total, nil
}

func (r *userRepository) Create(ctx context.Context, u domain.User) error {
	m := userModelFromDomain(u)
	if err := dbWithContext(ctx, r.db).Create(&m).Error; err != nil {
		return mapUniqueViolation(err)
	}
	return nil
}

func (r *userRepository) Update(ctx context.Context, u domain.User) error {
	res := dbWithContext(ctx, r.db).
		Model(&userModel{}).
		Where("company_id = ? AND id = ? AND version = ?", u.CompanyID, u.ID, u.Version).
		Updates(map[string]any{
			"name":                 u.Name,
			"username":             u.Username,
			"email":                u.Email,
			"status":               u.Status,
			"must_change_password": u.MustChangePassword,
			"version":              gorm.Expr("version + 1"),
			"updated_at":           u.UpdatedAt,
			"updated_by":           u.UpdatedBy,
		})
	if res.Error != nil {
		return mapUniqueViolation(res.Error)
	}
	if res.RowsAffected == 0 {
		var count int64
		if err := dbWithContext(ctx, r.db).Model(&userModel{}).Where("company_id = ? AND id = ?", u.CompanyID, u.ID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return domain.ErrUserNotFound
		}
		return domain.ErrConflictStale
	}
	return nil
}

func (r *userRepository) UpdateLastLogin(ctx context.Context, companyID, userID string, at time.Time) error {
	return dbWithContext(ctx, r.db).
		Model(&userModel{}).
		Where("company_id = ? AND id = ?", companyID, userID).
		UpdateColumn("last_login_at", at).Error
}
