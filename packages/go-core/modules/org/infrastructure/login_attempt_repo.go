package infrastructure

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
)

type loginAttemptModel struct {
	ID            string    `gorm:"column:id;primaryKey"`
	CompanyID     string    `gorm:"column:company_id"`
	Identifier    string    `gorm:"column:identifier"`
	UserID        *string   `gorm:"column:user_id"`
	Succeeded     bool      `gorm:"column:succeeded"`
	FailureReason *string   `gorm:"column:failure_reason"`
	IP            *string   `gorm:"column:ip"`
	UserAgent     *string   `gorm:"column:user_agent"`
	CreatedAt     time.Time `gorm:"column:created_at"`
}

func (loginAttemptModel) TableName() string { return "org.login_attempts" }

func (m loginAttemptModel) toDomain() domain.LoginAttempt {
	return domain.LoginAttempt{
		ID:            m.ID,
		CompanyID:     m.CompanyID,
		Identifier:    m.Identifier,
		UserID:        m.UserID,
		Succeeded:     m.Succeeded,
		FailureReason: m.FailureReason,
		IP:            m.IP,
		UserAgent:     m.UserAgent,
		CreatedAt:     m.CreatedAt,
	}
}

func loginAttemptModelFromDomain(a domain.LoginAttempt) loginAttemptModel {
	return loginAttemptModel{
		ID:            a.ID,
		CompanyID:     a.CompanyID,
		Identifier:    a.Identifier,
		UserID:        a.UserID,
		Succeeded:     a.Succeeded,
		FailureReason: a.FailureReason,
		IP:            a.IP,
		UserAgent:     a.UserAgent,
		CreatedAt:     a.CreatedAt,
	}
}

type loginAttemptRepository struct {
	db *gorm.DB
}

// NewLoginAttemptRepository creates a GORM-backed domain.LoginAttemptRepository.
func NewLoginAttemptRepository(db *gorm.DB) domain.LoginAttemptRepository {
	return &loginAttemptRepository{db: db}
}

func (r *loginAttemptRepository) Create(ctx context.Context, a domain.LoginAttempt) error {
	m := loginAttemptModelFromDomain(a)
	return dbWithContext(ctx, r.db).Create(&m).Error
}

func (r *loginAttemptRepository) List(ctx context.Context, companyID string, filter domain.LoginAttemptFilter, params domain.ListParams) ([]domain.LoginAttempt, int64, error) {
	q := dbWithContext(ctx, r.db).Model(&loginAttemptModel{}).Where("company_id = ?", companyID)
	if filter.UserID != nil {
		q = q.Where("user_id = ?", *filter.UserID)
	}
	if filter.Succeeded != nil {
		q = q.Where("succeeded = ?", *filter.Succeeded)
	}
	if filter.From != nil {
		q = q.Where("created_at >= ?", *filter.From)
	}
	if filter.To != nil {
		q = q.Where("created_at <= ?", *filter.To)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var models []loginAttemptModel
	if err := q.Order("created_at DESC").Offset(params.Offset()).Limit(params.PerPage).Find(&models).Error; err != nil {
		return nil, 0, err
	}

	out := make([]domain.LoginAttempt, 0, len(models))
	for _, m := range models {
		out = append(out, m.toDomain())
	}
	return out, total, nil
}
