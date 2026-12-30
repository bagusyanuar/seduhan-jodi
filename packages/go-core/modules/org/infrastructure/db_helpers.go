// Package infrastructure implements GORM models, repositories, and query readers for org.
package infrastructure

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/modules/org/domain"
)

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func escapeLike(s string) string {
	return likeEscaper.Replace(s)
}

func dbWithContext(ctx context.Context, db *gorm.DB) *gorm.DB {
	return trx.GetDB(ctx, db).WithContext(ctx)
}

func mapUniqueViolation(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return err
	}
	switch pgErr.ConstraintName {
	case "uq_org_users_company_username":
		return domain.ErrUsernameTaken
	case "uq_org_users_company_email":
		return domain.ErrEmailTaken
	case "uq_org_roles_company_name":
		return domain.ErrRoleNameTaken
	case "uq_org_locations_company_code":
		return domain.ErrLocationCodeTaken
	default:
		return err
	}
}
