package audit_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/migrations"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/contextutil"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/idgen"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/pkg/trx"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/audit"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/config"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/database"
	"github.com/bagusyanuar/seduhan-jodi/packages/go-core/platform/migrate"
)

type storedAuditRow struct {
	ID         string    `gorm:"column:id"`
	CompanyID  string    `gorm:"column:company_id"`
	OutletID   *string   `gorm:"column:outlet_id"`
	ActorID    *string   `gorm:"column:actor_id"`
	ApproverID *string   `gorm:"column:approver_id"`
	Action     string    `gorm:"column:action"`
	EntityType string    `gorm:"column:entity_type"`
	EntityID   string    `gorm:"column:entity_id"`
	Before     *string   `gorm:"column:before"`
	After      *string   `gorm:"column:after"`
	Reason     *string   `gorm:"column:reason"`
	RequestID  *string   `gorm:"column:request_id"`
	CreatedAt  time.Time `gorm:"column:created_at"`
}

func openMigratedDB(t *testing.T) (*gorm.DB, trx.Manager) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	db, err := database.Open(ctx, config.DB{
		URL:             dsn,
		MaxOpenConns:    5,
		MaxIdleConns:    2,
		ConnMaxLifetime: 5 * time.Minute,
	}, zap.NewNop())
	require.NoError(t, err)
	t.Cleanup(func() { _ = database.Close(db) })

	sqlDB, err := db.DB()
	require.NoError(t, err)

	runner, err := migrate.New(sqlDB, []migrate.Module{migrations.Module("platform")}, zap.NewNop())
	require.NoError(t, err)
	require.NoError(t, runner.Up(ctx))

	return db, trx.NewGormManager(db)
}

func cleanupAuditByEntityID(t *testing.T, db *gorm.DB, entityID string) {
	t.Helper()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = db.WithContext(ctx).Exec("DELETE FROM platform.audit_logs WHERE entity_id = ?", entityID).Error
	})
}

func TestRecord_NoCompany(t *testing.T) {
	t.Parallel()

	rec := audit.NewRecorder(nil)
	err := rec.Record(context.Background(), audit.Entry{
		Action:     "procurement.purchase_order.approve",
		EntityType: "procurement.purchase_order",
		EntityID:   idgen.New(),
	})
	require.ErrorIs(t, err, audit.ErrNoCompany)
}

func TestRecord_InvalidEntry(t *testing.T) {
	t.Parallel()

	rec := audit.NewRecorder(nil)
	ctx := contextutil.WithScope(context.Background(), contextutil.Scope{CompanyID: idgen.New()})

	cases := []struct {
		name  string
		entry audit.Entry
	}{
		{
			name: "missing action",
			entry: audit.Entry{
				EntityType: "procurement.purchase_order",
				EntityID:   idgen.New(),
			},
		},
		{
			name: "missing entity type",
			entry: audit.Entry{
				Action:   "procurement.purchase_order.approve",
				EntityID: idgen.New(),
			},
		},
		{
			name: "missing entity id",
			entry: audit.Entry{
				Action:     "procurement.purchase_order.approve",
				EntityType: "procurement.purchase_order",
			},
		},
		{
			name: "invalid entity id",
			entry: audit.Entry{
				Action:     "procurement.purchase_order.approve",
				EntityType: "procurement.purchase_order",
				EntityID:   "PO-001",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := rec.Record(ctx, tc.entry)
			require.ErrorIs(t, err, audit.ErrInvalidEntry)
		})
	}
}

func TestRecord_InTransaction_RollbackRemovesRow(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	rec := audit.NewRecorder(db)

	entityID := idgen.New()
	cleanupAuditByEntityID(t, db, entityID)

	ctx := contextutil.WithScope(context.Background(), contextutil.Scope{
		CompanyID: idgen.New(),
		UserID:    idgen.New(),
	})

	sentinel := errors.New("boom")
	err := txMgr.Execute(ctx, func(txCtx context.Context) error {
		require.NoError(t, rec.Record(txCtx, audit.Entry{
			Action:     "sales.order.void",
			EntityType: "sales.order",
			EntityID:   entityID,
			Before:     map[string]any{"status": "OPEN"},
			After:      map[string]any{"status": "VOID"},
			Reason:     "customer cancelled",
		}))
		return sentinel
	})
	require.ErrorIs(t, err, sentinel)

	var count int64
	require.NoError(t, db.Table("platform.audit_logs").Where("entity_id = ?", entityID).Count(&count).Error)
	assert.Zero(t, count)
}

func TestRecord_InTransaction_CommitKeepsRow(t *testing.T) {
	db, txMgr := openMigratedDB(t)
	rec := audit.NewRecorder(db)

	companyID := idgen.New()
	outletID := idgen.New()
	actorID := idgen.New()
	entityID := idgen.New()
	cleanupAuditByEntityID(t, db, entityID)

	ctx := contextutil.WithScope(context.Background(), contextutil.Scope{
		CompanyID: companyID,
		OutletID:  outletID,
		UserID:    actorID,
	})

	beforeVal := map[string]any{"status": "DRAFT", "total": 10000}
	afterVal := map[string]any{"status": "APPROVED", "total": 15000}

	err := txMgr.Execute(ctx, func(txCtx context.Context) error {
		return rec.Record(txCtx, audit.Entry{
			Action:     "procurement.purchase_order.approve",
			EntityType: "procurement.purchase_order",
			EntityID:   entityID,
			Before:     beforeVal,
			After:      afterVal,
			Reason:     "urgent restock",
		})
	})
	require.NoError(t, err)

	var row storedAuditRow
	require.NoError(t, db.Table("platform.audit_logs").Where("entity_id = ?", entityID).Take(&row).Error)

	assert.NotEmpty(t, row.ID)
	assert.Equal(t, companyID, row.CompanyID)
	require.NotNil(t, row.OutletID)
	assert.Equal(t, outletID, *row.OutletID)
	require.NotNil(t, row.ActorID)
	assert.Equal(t, actorID, *row.ActorID)
	assert.Nil(t, row.ApproverID)
	assert.Equal(t, "procurement.purchase_order.approve", row.Action)
	assert.Equal(t, "procurement.purchase_order", row.EntityType)
	assert.Equal(t, entityID, row.EntityID)
	require.NotNil(t, row.Reason)
	assert.Equal(t, "urgent restock", *row.Reason)
	assert.Nil(t, row.RequestID)
	assert.False(t, row.CreatedAt.IsZero())

	require.NotNil(t, row.Before)
	var gotBefore map[string]any
	require.NoError(t, json.Unmarshal([]byte(*row.Before), &gotBefore))
	assert.Equal(t, "DRAFT", gotBefore["status"])
	assert.Equal(t, float64(10000), gotBefore["total"])

	require.NotNil(t, row.After)
	var gotAfter map[string]any
	require.NoError(t, json.Unmarshal([]byte(*row.After), &gotAfter))
	assert.Equal(t, "APPROVED", gotAfter["status"])
	assert.Equal(t, float64(15000), gotAfter["total"])
}

func TestRecord_ScopeFromContext(t *testing.T) {
	db, _ := openMigratedDB(t)
	rec := audit.NewRecorder(db)

	companyID := idgen.New()
	outletID := idgen.New()
	actorID := idgen.New()
	approverID := idgen.New()
	requestID := "req-12345"
	entityID := idgen.New()
	cleanupAuditByEntityID(t, db, entityID)

	ctx := contextutil.WithScope(context.Background(), contextutil.Scope{
		CompanyID: companyID,
		OutletID:  outletID,
		UserID:    actorID,
	})
	ctx = contextutil.WithSupervisorID(ctx, approverID)
	ctx = contextutil.WithRequestID(ctx, requestID)

	err := rec.Record(ctx, audit.Entry{
		Action:     "sales.order.void",
		EntityType: "sales.order",
		EntityID:   entityID,
	})
	require.NoError(t, err)

	var row storedAuditRow
	require.NoError(t, db.Table("platform.audit_logs").Where("entity_id = ?", entityID).Take(&row).Error)

	assert.Equal(t, companyID, row.CompanyID)
	require.NotNil(t, row.OutletID)
	assert.Equal(t, outletID, *row.OutletID)
	require.NotNil(t, row.ActorID)
	assert.Equal(t, actorID, *row.ActorID)
	require.NotNil(t, row.ApproverID)
	assert.Equal(t, approverID, *row.ApproverID)
	require.NotNil(t, row.RequestID)
	assert.Equal(t, requestID, *row.RequestID)
}

func TestRecord_SystemProcess_NullActor(t *testing.T) {
	db, _ := openMigratedDB(t)
	rec := audit.NewRecorder(db)

	companyID := idgen.New()
	entityID := idgen.New()
	cleanupAuditByEntityID(t, db, entityID)

	ctx := contextutil.WithScope(context.Background(), contextutil.Scope{
		CompanyID: companyID,
	})

	err := rec.Record(ctx, audit.Entry{
		Action:     "org.company.setup",
		EntityType: "org.company",
		EntityID:   entityID,
	})
	require.NoError(t, err)

	var row storedAuditRow
	require.NoError(t, db.Table("platform.audit_logs").Where("entity_id = ?", entityID).Take(&row).Error)

	assert.Equal(t, companyID, row.CompanyID)
	assert.Nil(t, row.OutletID)
	assert.Nil(t, row.ActorID)
	assert.Nil(t, row.ApproverID)
	assert.Nil(t, row.Reason)
	assert.Nil(t, row.RequestID)
}

func TestRecord_NilBeforeAfter(t *testing.T) {
	db, _ := openMigratedDB(t)
	rec := audit.NewRecorder(db)

	ctx := contextutil.WithScope(context.Background(), contextutil.Scope{
		CompanyID: idgen.New(),
		UserID:    idgen.New(),
	})

	createdEntityID := idgen.New()
	deletedEntityID := idgen.New()
	typedNilEntityID := idgen.New()
	cleanupAuditByEntityID(t, db, createdEntityID)
	cleanupAuditByEntityID(t, db, deletedEntityID)
	cleanupAuditByEntityID(t, db, typedNilEntityID)

	type dummyPayload struct {
		Name string `json:"name"`
	}
	var typedNil *dummyPayload

	require.NoError(t, rec.Record(ctx, audit.Entry{
		Action:     "catalog.menu_item.create",
		EntityType: "catalog.menu_item",
		EntityID:   createdEntityID,
		Before:     nil,
		After:      map[string]any{"name": "Es Kopi Susu"},
	}))

	require.NoError(t, rec.Record(ctx, audit.Entry{
		Action:     "catalog.menu_item.delete",
		EntityType: "catalog.menu_item",
		EntityID:   deletedEntityID,
		Before:     map[string]any{"name": "Es Kopi Susu"},
		After:      nil,
	}))

	require.NoError(t, rec.Record(ctx, audit.Entry{
		Action:     "catalog.menu_item.create",
		EntityType: "catalog.menu_item",
		EntityID:   typedNilEntityID,
		Before:     typedNil,
		After:      &dummyPayload{Name: "Es Kopi Susu"},
	}))

	var createdRow storedAuditRow
	require.NoError(t, db.Table("platform.audit_logs").Where("entity_id = ?", createdEntityID).Take(&createdRow).Error)
	assert.Nil(t, createdRow.Before)
	assert.NotNil(t, createdRow.After)

	var deletedRow storedAuditRow
	require.NoError(t, db.Table("platform.audit_logs").Where("entity_id = ?", deletedEntityID).Take(&deletedRow).Error)
	assert.NotNil(t, deletedRow.Before)
	assert.Nil(t, deletedRow.After)

	var typedNilRow storedAuditRow
	require.NoError(t, db.Table("platform.audit_logs").Where("entity_id = ?", typedNilEntityID).Take(&typedNilRow).Error)
	assert.Nil(t, typedNilRow.Before)
	assert.NotNil(t, typedNilRow.After)
}
