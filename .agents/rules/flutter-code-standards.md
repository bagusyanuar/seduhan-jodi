---
description: Dart/Flutter code standards. Effective Dart naming with layer suffixes, thin pages and sections, rebuild and isolate performance, lifecycle and null safety.
trigger: glob
globs: "apps/pos/**,apps/kds/**,apps/ess/**,packages/dart/**"
paths:
  - "apps/pos/**"
  - "apps/kds/**"
  - "apps/ess/**"
  - "packages/dart/**"
---

# Dart & Flutter Code Standards

## 1. Naming
- Files and directories `snake_case.dart`; classes, enums, typedefs, extensions `PascalCase`; variables, functions, constants `lowerCamelCase` (no `SCREAMING_CAPS`).

| Kind | File | Class |
|---|---|---|
| Entity | `order.dart` | `Order` (no `Entity` suffix) |
| Repository interface | `<feature>_repository.dart` | `abstract interface class <Feature>Repository` |
| UseCase | `<verb>_<noun>_usecase.dart` | `<Verb><Noun>UseCase` (e.g. `SettleBillUseCase`) |
| Model / DTO | `<name>_model.dart` | `<Name>Model` |
| Mapper (ACL) | `<name>_mapper.dart` | `extension <Name>Mapper on <Name>Model` |
| Data sources | `<feature>_local_datasource.dart`, `_remote_`, `_mock_` | `<Feature>LocalDataSource` + `...Impl` |
| Repository impl | `<feature>_repository_impl.dart` | `<Feature>RepositoryImpl` |
| Page | `<name>_page.dart` | `<Name>Page` (never `Screen`/`View`) |
| Section / widget | `<name>_section.dart`, `<name>.dart` | `<Name>Section`, `<Name>` |
| Notifier / providers | `<name>_notifier.dart`, `<feature>_providers.dart` | `<Name>Notifier`, `<name>Provider` |
| Shared UI kit | `s_<name>.dart` in `seduhan_ui` | `S<Name>` (`SButton`, `SCard`, `SNumpad`, `SMoneyText`) |

## 2. Widgets
- **Thin pages:** `*_page.dart` only orchestrates (`Scaffold`, `SafeArea`, `AsyncValue` handling, assembling sections). Sections go to `presentation/widgets/<name>_section.dart`.
- Prefer `const` constructors and widgets.
- Extract widget classes; never `Widget _buildSomething()` helpers.
- Always accept `super.key`.

## 3. Performance (cashier speed)
- **Scoped rebuilds:** `ref.watch(provider.select(...))` and focused `Consumer`s in high-frequency screens (menu grid, order lines, totals) so one change never rebuilds the whole page.
- **Pure, cheap `build()`:** no sorting, filtering, parsing, or hashing in `build()`; derive state in providers.
- **Offload heavy work** (PIN hashing, receipt rasterization, large aggregations) with `Isolate.run(...)`.
- **Lazy lists:** `ListView.builder`, `GridView.builder`, slivers for catalogs, bills, and histories. Never `Column(children: items.map(...))` in a scroll view; avoid nested `shrinkWrap: true`.
- **Keyboard-safe forms:** no `LayoutBuilder` + `IntrinsicHeight` + `Spacer` around text fields; use `Column → Expanded(SingleChildScrollView)` with the CTA pinned, or slivers.
- No `TweenAnimationBuilder`/`setState` just for text field focus; use `InputDecoration` states and `WidgetStateColor`.
- `RepaintBoundary` around shadowed cards, charts, and repeating animations; pass static subtrees via `child:` in `AnimatedBuilder`; prefer `FadeTransition` over animating `Opacity`; no `BackdropFilter` in lists.
- No overshoot curves on `AnimatedContainer` (negative blur/border assertions); overshoot only on scale transitions.

## 4. Lifecycle & Safety
- Dispose controllers, focus nodes, and subscriptions in `dispose()`.
- `if (!context.mounted) return;` after every `await` before using `BuildContext`.
- Avoid `!`; prefer `?.`, `??`, pattern matching.
- No `print()`; use the shared logger. Never log PII, tokens, PINs, or payment payloads.
