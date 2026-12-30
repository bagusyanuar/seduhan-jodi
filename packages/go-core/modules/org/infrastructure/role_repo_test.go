package infrastructure

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func TestUserRoleRepository_ListSQLUsesTableAlias(t *testing.T) {
	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  "host=localhost user=test dbname=test",
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		DryRun:               true,
		DisableAutomaticPing: true,
	})
	require.NoError(t, err)

	var lastSQL string
	require.NoError(t, db.Callback().Query().After("gorm:query").Register("test:capture_sql", func(tx *gorm.DB) {
		lastSQL = tx.Statement.SQL.String()
	}))

	repo := NewUserRoleRepository(db)

	_, err = repo.ListByUser(context.Background(), "comp-1", "user-1")
	require.NoError(t, err)
	assert.Contains(t, lastSQL, `FROM org.roles AS r`)

	_, err = repo.ListByUsers(context.Background(), "comp-1", []string{"user-1", "user-2"})
	require.NoError(t, err)
	assert.Contains(t, lastSQL, `FROM org.roles AS r`)
}
