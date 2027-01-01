---
description: Entity and schema conventions. UUID v7, outlet/company scope, schema-qualified tables, money and decimal types, soft delete, GORM models with mappers.
trigger: glob
globs: "**/domain/**/*.go,**/infrastructure/**/*.go,**/migrations/**"
paths:
  - "**/domain/**/*.go"
  - "**/infrastructure/**/*.go"
  - "**/migrations/**"
---

# Data Modeling

## 1. Domain Entities (`modules/<module>/domain/`)
- No GORM imports or `gorm:"..."` tags in domain.
- **Primary keys: UUID v7** (string), generated in constructors with `uuid.Must(uuid.NewV7()).String()` (`github.com/google/uuid`).
- **Client-generated IDs:** entities created on tablets (orders, order operations, payments, shifts) accept an ID supplied by the client; generate one only when empty.
- Scope fields per `multi-outlet.md`: `OutletID` for outlet-level data, `CompanyID` for company-level master data.
- Money: `money.Money`. Quantities and conversion factors: `decimal.Decimal`. See `money-precision.md`.
- Audit fields: `CreatedAt`, `UpdatedAt time.Time`, `DeletedAt *time.Time`; add `CreatedBy`/`UpdatedBy` for user-editable business records.

```go
type MenuItem struct {
    ID        string
    CompanyID string
    Name      string
    BasePrice money.Money
    IsActive  bool
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt *time.Time
}

func NewMenuItem(companyID, name string, price money.Money) *MenuItem {
    now := time.Now()
    return &MenuItem{
        ID:        uuid.Must(uuid.NewV7()).String(),
        CompanyID: companyID,
        Name:      name,
        BasePrice: price,
        IsActive:  true,
        CreatedAt: now,
        UpdatedAt: now,
    }
}
```

## 2. GORM Models (`modules/<module>/infrastructure/`)
- File `<entity>_model.go`, struct `<Entity>Model`, explicit `column:` tags and SQL types.
- `TableName()` returns the **schema-qualified** name: `"catalog.menu_items"`.
- Bidirectional mappers: `(m *<Entity>Model) ToDomain() *domain.<Entity>` and `<Entity>ModelFromDomain(e *domain.<Entity>) *<Entity>Model`.
- Prefer explicit relational columns over `JSONB` for structured attributes. JSONB is acceptable for event payloads and audit snapshots.

## 3. SQL Types
| Data | PostgreSQL |
|---|---|
| IDs | `UUID` |
| Money | `BIGINT` |
| Quantities, factors | `NUMERIC(14,4)` |
| Timestamps | `TIMESTAMPTZ` |
| Status/enum | `VARCHAR(50)` with a `CHECK` constraint |

## 4. Migrations
- Schema changes go through versioned SQL migrations in the owning module's folder (`migrations/<module>/`, timestamped, own version table; `db-migration` skill, ADR-0008). **Never use GORM AutoMigrate.**
- No foreign keys into another module's schema (only same schema or `org`).
- Soft-delete uniqueness uses partial indexes: `... WHERE deleted_at IS NULL`.
