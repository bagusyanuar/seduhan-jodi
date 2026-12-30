package infrastructure

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
)

type userIdentityModel struct {
	ID                string     `gorm:"column:id;primaryKey"`
	CompanyID         string     `gorm:"column:company_id"`
	UserID            string     `gorm:"column:user_id"`
	Provider          string     `gorm:"column:provider"`
	Subject           string     `gorm:"column:subject"`
	PasswordHash      *string    `gorm:"column:password_hash"`
	PasswordChangedAt *time.Time `gorm:"column:password_changed_at"`
	CreatedAt         time.Time  `gorm:"column:created_at"`
	UpdatedAt         time.Time  `gorm:"column:updated_at"`
}

func (userIdentityModel) TableName() string { return "org.user_identities" }

func (m userIdentityModel) toDomain() domain.UserIdentity {
	return domain.UserIdentity{
		ID:                m.ID,
		CompanyID:         m.CompanyID,
		UserID:            m.UserID,
		Provider:          m.Provider,
		Subject:           m.Subject,
		PasswordHash:      m.PasswordHash,
		PasswordChangedAt: m.PasswordChangedAt,
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
	}
}

func userIdentityModelFromDomain(idn domain.UserIdentity) userIdentityModel {
	return userIdentityModel{
		ID:                idn.ID,
		CompanyID:         idn.CompanyID,
		UserID:            idn.UserID,
		Provider:          idn.Provider,
		Subject:           idn.Subject,
		PasswordHash:      idn.PasswordHash,
		PasswordChangedAt: idn.PasswordChangedAt,
		CreatedAt:         idn.CreatedAt,
		UpdatedAt:         idn.UpdatedAt,
	}
}

type userIdentityRepository struct {
	db *gorm.DB
}

// NewUserIdentityRepository creates a GORM-backed domain.UserIdentityRepository.
func NewUserIdentityRepository(db *gorm.DB) domain.UserIdentityRepository {
	return &userIdentityRepository{db: db}
}

func (r *userIdentityRepository) GetByUserAndProvider(ctx context.Context, companyID, userID, provider string) (domain.UserIdentity, error) {
	var m userIdentityModel
	err := dbWithContext(ctx, r.db).
		Where("company_id = ? AND user_id = ? AND provider = ?", companyID, userID, provider).
		First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.UserIdentity{}, domain.ErrIdentityNotFound
	}
	if err != nil {
		return domain.UserIdentity{}, err
	}
	return m.toDomain(), nil
}

func (r *userIdentityRepository) GetByProviderSubject(ctx context.Context, provider, subject string) (domain.UserIdentity, error) {
	var m userIdentityModel
	err := dbWithContext(ctx, r.db).
		Where("provider = ? AND subject = ?", provider, subject).
		First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.UserIdentity{}, domain.ErrIdentityNotFound
	}
	if err != nil {
		return domain.UserIdentity{}, err
	}
	return m.toDomain(), nil
}

func (r *userIdentityRepository) Create(ctx context.Context, idn domain.UserIdentity) error {
	m := userIdentityModelFromDomain(idn)
	return dbWithContext(ctx, r.db).Create(&m).Error
}

func (r *userIdentityRepository) Update(ctx context.Context, idn domain.UserIdentity) error {
	res := dbWithContext(ctx, r.db).
		Model(&userIdentityModel{}).
		Where("company_id = ? AND id = ?", idn.CompanyID, idn.ID).
		Updates(map[string]any{
			"password_hash":       idn.PasswordHash,
			"password_changed_at": idn.PasswordChangedAt,
			"updated_at":          idn.UpdatedAt,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrIdentityNotFound
	}
	return nil
}
