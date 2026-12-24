---
name: bento-grid-ui
description: >-
  Build Bento Grid layouts and reusable BentoCard components in the ESS app (phone) using Material 3
  surface tokens, responsive Row/Column/Sliver grids, clipped InkWell ripples, and overflow-safe
  tile content. Use when designing or implementing Bento Grid screens, dashboards, or cards.
---

> **ESS only.** POS and KDS use dense operational layouts, not bento (`flutter-ui-ux.md`). Ported from the previous vgreen project; tokens and brand come from `packages/dart/ui`.

# Bento Grid UI

Build modular, responsive **Bento Grid** layouts for the ESS app following Material 3 theming and overflow-safety rules.

## Prerequisites
1. Check `packages/dart/ui` theme tokens for existing spacing/radius tokens; if missing, define shared Bento tokens (e.g., `gridGap = 12.0`, `cardRadius = 20.0`, `cardPadding = 16.0`).
2. Check `packages/dart/ui/lib/src/widgets/s_bento_card.dart`; if missing, create the shared `SBentoCard` primitive before building feature-specific tiles.

## Step-by-Step Procedure

### 1. Create or Reuse Semi-Headless `SBentoCard` (`packages/dart/ui/lib/src/widgets/s_bento_card.dart`)
- Design `SBentoCard` as a **semi-headless** primitive: provide structure, clipped tap behavior, and sensible Material 3 defaults while leaving content and visual enhancements open to the page layer.
- Support `SBentoCardVariant` (`tonal`, `elevated`, `outlined`), `super.key`, `required Widget child`, optional `Widget? header` / `Widget? footer` slots if needed, `VoidCallback? onTap`, `Color? backgroundColor`, `EdgeInsetsGeometry? padding`, `double? borderRadius`, `BorderSide? borderSide`, and `List<BoxShadow>? shadows`.
- Use `Material` + `InkWell` with matching `BorderRadius` (`20` dp default) and subtle `BorderSide` (`colorScheme.outlineVariant`) so Android tap ripples clip cleanly inside rounded corners.
- Default `SBentoCardVariant.tonal` background to `Theme.of(context).colorScheme.surfaceContainerLow` on top of a clean `colorScheme.surface` page background (never hardcode light/dark hex colors). When placing `STextField` or other inputs inside a tonal `SBentoCard`, prefer `outlined` (`surface` fill) with `8/10/12` dp scaled nested radius (`10` dp default for `medium`). Keep `SBentoCard` completely decoupled from `features/` or Riverpod providers.

### 2. Compose the Bento Grid Layout as Section Widgets
- Keep `<Feature>Page` thin: extract Bento grid blocks into dedicated section widgets (e.g., `presentation/widgets/<feature>_bento_section.dart`) and assemble them inside the page's scrollable container (`ListView`, `SingleChildScrollView`, or `CustomScrollView` wrapped in `SafeArea`).
- Combine `Row` + `Expanded` + `Column` (with `IntrinsicHeight` only when equal-height side-by-side tiles are strictly needed) or `SliverGrid` for structured 1x1, 2x1, and 1x2 tiles.
- Keep gaps uniform across rows and columns using the centralized Bento spacing token.

### 3. Handle Tile Content & Async States
- Guard text inside compact tiles with `maxLines` and `TextOverflow.ellipsis`.
- Ensure interactive tiles meet the `48x48` dp minimum touch target.
- Render explicit **loading** (e.g., skeleton/progress), **empty**, and **error** states inside tiles or at the grid level when driven by Riverpod `AsyncValue`.

### 4. Verify & Test
- Add or update widget tests in `test/` checking both standard and narrow Android viewport sizes (`MediaQuery` / `tester.view.physicalSize`) to ensure zero `RenderFlex` overflow errors.
- Run:
  ```bash
  dart format .
  flutter analyze
  flutter test
  ```
