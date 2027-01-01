---
description: Cross-module side effects via domain events and the transactional outbox. At-least-once delivery, idempotent consumers.
trigger: glob
globs: "**/usecase/**/*.go,**/domain/events.go,**/*consumer*.go,**/module.go,**/platform/outbox/**,**/platform/eventbus/**,**/platform/worker*.go"
paths:
  - "**/usecase/**/*.go"
  - "**/domain/events.go"
  - "**/*consumer*.go"
  - "**/module.go"
  - "**/platform/outbox/**"
  - "**/platform/eventbus/**"
  - "**/platform/worker*.go"
---

# Events & Transactional Outbox

Cross-module side effects (sale reduces stock, sale posts a journal, goods receipt creates a payable, payroll posts expenses) are asynchronous and event-driven. Catalog of events: `docs/architecture/modules-and-events.md`.

## 1. Publishing
- Insert the event into the outbox table (`platform.outbox`) **in the same database transaction** as the state change. Never publish to a broker or call another module after commit.
- Event names: `<module>.<entity>_<past_tense_verb>`, e.g. `sales.order_paid`, `procurement.goods_received`, `hr.payroll_finalized`.
- Payload: JSON with `event_id` (UUID v7), `event_type`, `version`, `occurred_at`, `company_id`, `outlet_id` (when applicable), `aggregate_id`, and the data consumers need. Do not make consumers query back for basic facts.
- Event types and payload structs are declared in the publishing module's `domain/events.go`.
- Payload changes are versioned (`version: 2`); consumers support the previous version during rollout.

## 2. Consuming
- Delivery is **at-least-once**. Every consumer is **idempotent**: record processed `event_id`s per consumer (`platform.processed_events`) in the same transaction as its effect.
- Consumers live in the consuming module's `delivery/` (event handler), call its own usecase, and never touch the publisher's tables.
- Process events for the same aggregate in order. Do not assume global ordering.
- Failures retry with backoff. After the retry limit, move the event to a dead-letter state and log it with `event_id`; never drop silently.

## 3. What Stays Synchronous
- Validation and reads needed to accept a request (e.g. checking a menu item exists and is active) may use another module's read interface synchronously.
- Anything that **changes** another module's data goes through an event.
