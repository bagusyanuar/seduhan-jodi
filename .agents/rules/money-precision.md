---
description: Money and quantity precision across Go, Dart, TypeScript, SQL, and the API. Never use floats for money.
trigger: always_on
---

# Money & Quantity Precision

## 1. Money
| Layer | Representation |
|---|---|
| Go | `money.Money` (`pkg/money`), integer minor units |
| PostgreSQL | `BIGINT` (minor units) |
| SQLite (tablet) | `INTEGER` (minor units) |
| API (OpenAPI) | `integer` / `int64`, minor units |
| Dart | `int` |
| TypeScript | `number` (safe for IDR), formatted only at display time |

- **NEVER** use `float64`, `double`, or JS float arithmetic for money calculations.
- Currency is IDR. Rounding rules (per line vs per bill, tax rounding, cash rounding) are defined as business rules in the PRD; implement exactly those, never ad hoc.

## 2. Quantities & Conversion Factors
| Layer | Representation |
|---|---|
| Go | `decimal.Decimal` (`shopspring/decimal`) |
| PostgreSQL | `NUMERIC(14,4)` |
| API | decimal **string** (e.g. `"0.2500"`) |
| Dart | `Decimal` (`decimal` package) |
| TypeScript | string at the boundary; a decimal library for arithmetic |

Applies to stock quantities, recipe portions, UoM conversion factors, and thresholds.
Rates and percentages (such as tax rates and discount percentages) also use decimal strings in the API and `decimal.Decimal` / `NUMERIC`, never `type: number` (floats).

## 3. Calculations Duplicated Across Stacks
Price, tax (PB1/PPN), service charge, and discount calculations exist in both Go (authoritative) and Dart (display on the tablet).
- The Go API **revalidates** every total it receives.
- Both implementations run against the **same shared fixture file** (inputs and expected outputs). A change to a pricing rule updates the fixtures first.
