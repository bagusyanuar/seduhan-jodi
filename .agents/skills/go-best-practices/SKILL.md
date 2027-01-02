---
name: go-best-practices
description: >-
  Robustness recipes for Go and GORM that the rules do not cover: transactions, row locking and
  deadlocks, batch writes, document numbering, and goroutine safety. Use when writing or refactoring
  code with concurrent updates, multi-row writes, or background goroutines.
---

# Go Robustness Recipes

Query basics (N+1, pagination, column selection, context, limit hacks) are in `go-query-optimization.md`; errors in `go-error-handling.md`; money in `money-precision.md`; indexes in the `db-migration` skill. They are not repeated here.

## 1. Database

### 1.1 Atomic Transactions
* Usecases open transactions through `trx.Manager` (`pkg/trx`), which rolls back on error or panic and joins an already open transaction. Do not call `db.Transaction` from a module.
* Pass `txCtx` to every call inside. Repositories pick the transaction up with `trx.GetDB(ctx, r.db)`.
* Keep it short: no HTTP or other slow calls inside.
```go
err := deps.Tx.Execute(ctx, func(txCtx context.Context) error {
    if err := deps.Roles.Create(txCtx, role); err != nil {
        return err // rollback
    }
    return deps.Roles.ReplacePermissions(txCtx, role.ID, codes)
})
```

### 1.2 Batch Writes
* Never `Create` or `Updates` in a loop.
* Insert with `CreateInBatches` (100 to 500 rows).
* Update many rows in one round trip with `clause.OnConflict`:
```go
if err := trx.GetDB(ctx, r.db).Clauses(clause.OnConflict{
    Columns:   []clause.Column{{Name: "id"}},
    DoUpdates: clause.AssignmentColumns([]string{"physical_qty", "diff_qty", "notes", "updated_at"}),
}).Create(&models).Error; err != nil {
    return err
}
```

### 1.3 Row Locking and Deadlocks
For concurrent balance changes (stock, credit) and state transitions (`Approve`, `Reject`, `Submit`):
1. **Prefetch read-only data** (items, UoMs, conversions, recipes) **before** taking write locks, so `FOR UPDATE` locks are held briefly.
2. **Sort target IDs** before `SELECT ... FOR UPDATE` on several rows, so two transactions lock in the same order.
3. **Lazy rows:** when the balance row may not exist yet, `INSERT ... ON CONFLICT DO NOTHING`, then lock it with `clause.Locking{Strength: "UPDATE"}`, inside the transaction.

For edits from a form, an optimistic `version` column is enough (`Update` in `modules/org/infrastructure/role_repo.go`).

### 1.4 Document Numbers
Use `platform/docnumber` (`Generator.Next(ctx, companyID, prefix, t)`), inside the same transaction as the document insert; it returns `ErrNoTransaction` otherwise. It is gap-free per company, prefix, and month. Never compute `COUNT + 1` or `MAX + 1`.

## 2. Concurrency

* A goroutine outside the HTTP lifecycle has a stop path and recovers its own panics; an unhandled panic kills the process.
```go
go func() {
    defer func() {
        if r := recover(); r != nil {
            log.Error("panic recovered in background task", zap.Any("error", r), zap.Stack("stack"))
        }
    }()
    processAsyncJob(ctx)
}()
```
* Fan out with `golang.org/x/sync/errgroup` (`errgroup.WithContext`) so one failure cancels the rest; avoid a bare `sync.WaitGroup`.
* A send or receive that can block uses `select` with `ctx.Done()` or a timeout.

## 3. Errors
Never discard an error with `_ =` in business logic: handle it, log it, or return it wrapped with `%w`.

## 4. Checklist
- [ ] Multi-step writes go through `trx.Manager` with `txCtx` passed to every call
- [ ] No per-row writes in a loop
- [ ] Concurrent updates protected by a lock, an atomic `UPDATE`, or a `version` check; multi-row locks in sorted order
- [ ] Document numbers from `platform/docnumber`
- [ ] Every new goroutine has a stop path and `recover`
- [ ] No swallowed errors
