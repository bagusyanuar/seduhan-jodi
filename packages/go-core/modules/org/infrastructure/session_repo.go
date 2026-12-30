package infrastructure

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
)

type sessionModel struct {
	ID                string     `gorm:"column:id;primaryKey"`
	CompanyID         string     `gorm:"column:company_id"`
	UserID            string     `gorm:"column:user_id"`
	RefreshTokenHash  string     `gorm:"column:refresh_token_hash"`
	PreviousTokenHash *string    `gorm:"column:previous_token_hash"`
	RotatedAt         *time.Time `gorm:"column:rotated_at"`
	UserAgent         *string    `gorm:"column:user_agent"`
	IP                *string    `gorm:"column:ip"`
	CreatedAt         time.Time  `gorm:"column:created_at"`
	LastUsedAt        time.Time  `gorm:"column:last_used_at"`
	ExpiresAt         time.Time  `gorm:"column:expires_at"`
	RevokedAt         *time.Time `gorm:"column:revoked_at"`
	RevokedReason     *string    `gorm:"column:revoked_reason"`
}

func (sessionModel) TableName() string { return "org.sessions" }

func (m sessionModel) toDomain() domain.Session {
	return domain.Session{
		ID:                m.ID,
		CompanyID:         m.CompanyID,
		UserID:            m.UserID,
		RefreshTokenHash:  m.RefreshTokenHash,
		PreviousTokenHash: m.PreviousTokenHash,
		RotatedAt:         m.RotatedAt,
		UserAgent:         m.UserAgent,
		IP:                m.IP,
		CreatedAt:         m.CreatedAt,
		LastUsedAt:        m.LastUsedAt,
		ExpiresAt:         m.ExpiresAt,
		RevokedAt:         m.RevokedAt,
		RevokedReason:     m.RevokedReason,
	}
}

func sessionModelFromDomain(s domain.Session) sessionModel {
	return sessionModel{
		ID:                s.ID,
		CompanyID:         s.CompanyID,
		UserID:            s.UserID,
		RefreshTokenHash:  s.RefreshTokenHash,
		PreviousTokenHash: s.PreviousTokenHash,
		RotatedAt:         s.RotatedAt,
		UserAgent:         s.UserAgent,
		IP:                s.IP,
		CreatedAt:         s.CreatedAt,
		LastUsedAt:        s.LastUsedAt,
		ExpiresAt:         s.ExpiresAt,
		RevokedAt:         s.RevokedAt,
		RevokedReason:     s.RevokedReason,
	}
}

type sessionRepository struct {
	db *gorm.DB
}

// NewSessionRepository creates a GORM-backed domain.SessionRepository.
func NewSessionRepository(db *gorm.DB) domain.SessionRepository {
	return &sessionRepository{db: db}
}

func (r *sessionRepository) GetByID(ctx context.Context, companyID, id string) (domain.Session, error) {
	var m sessionModel
	err := dbWithContext(ctx, r.db).Where("company_id = ? AND id = ?", companyID, id).First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	if err != nil {
		return domain.Session{}, err
	}
	return m.toDomain(), nil
}

func (r *sessionRepository) GetByIDForUpdate(ctx context.Context, id string) (domain.Session, error) {
	var m sessionModel
	err := dbWithContext(ctx, r.db).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ?", id).
		First(&m).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Session{}, domain.ErrSessionNotFound
	}
	if err != nil {
		return domain.Session{}, err
	}
	return m.toDomain(), nil
}

func (r *sessionRepository) ListActiveByUser(ctx context.Context, companyID, userID string, now time.Time, idleTTL time.Duration) ([]domain.Session, error) {
	idleCutoff := now.Add(-idleTTL)
	var models []sessionModel
	err := dbWithContext(ctx, r.db).
		Where("company_id = ? AND user_id = ? AND revoked_at IS NULL AND expires_at > ? AND last_used_at > ?", companyID, userID, now, idleCutoff).
		Order("last_used_at DESC").
		Find(&models).Error
	if err != nil {
		return nil, err
	}
	out := make([]domain.Session, 0, len(models))
	for _, m := range models {
		out = append(out, m.toDomain())
	}
	return out, nil
}

func (r *sessionRepository) Create(ctx context.Context, s domain.Session) error {
	m := sessionModelFromDomain(s)
	return dbWithContext(ctx, r.db).Create(&m).Error
}

func (r *sessionRepository) Update(ctx context.Context, s domain.Session) error {
	res := dbWithContext(ctx, r.db).
		Model(&sessionModel{}).
		Where("company_id = ? AND id = ?", s.CompanyID, s.ID).
		Updates(map[string]any{
			"refresh_token_hash":  s.RefreshTokenHash,
			"previous_token_hash": s.PreviousTokenHash,
			"rotated_at":          s.RotatedAt,
			"last_used_at":        s.LastUsedAt,
			"revoked_at":          s.RevokedAt,
			"revoked_reason":      s.RevokedReason,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrSessionNotFound
	}
	return nil
}

func (r *sessionRepository) RevokeByUser(ctx context.Context, companyID, userID, reason string, at time.Time, exceptSessionID string) error {
	q := dbWithContext(ctx, r.db).
		Model(&sessionModel{}).
		Where("company_id = ? AND user_id = ? AND revoked_at IS NULL", companyID, userID)
	if exceptSessionID != "" {
		q = q.Where("id <> ?", exceptSessionID)
	}
	return q.Updates(map[string]any{
		"revoked_at":     at,
		"revoked_reason": reason,
	}).Error
}
