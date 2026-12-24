---
description: Flutter UI/UX for POS and KDS (tablet landscape) and ESS (phone portrait). S UI kit, tokens, touch targets, tabular money, status semantics, async/sync states, UX writing, anti AI slop.
trigger: glob
globs: "apps/pos/**,apps/kds/**,apps/ess/**,packages/dart/ui/**"
paths:
  - "apps/pos/**"
  - "apps/kds/**"
  - "apps/ess/**"
  - "packages/dart/ui/**"
---

# Flutter UI & UX

Shared visual principles with the backoffice: `design-system.md` (roles over palette, restraint, no AI slop). Tokens come from the shared design token source (ADR-0003); brand palette pending the client.

## 1. Form Factors
- **POS (tablet landscape, Android + iPad):** two-pane layout: menu categories and item grid on the left, the active order ticket with totals and primary actions on the right. Table map and open bills are one tap away. No phone-style bottom sheets for primary flows; use side panels and dialogs sized for tablets.
- **KDS (tablet landscape, mounted):** large, high-contrast order cards in columns by status, readable from a distance, elapsed-time indicators, one-tap status changes. No dense forms.
- **ESS (phone portrait):** thumb-zone actions, bottom navigation, one task per screen (clock in/out, leave request, payslip). A bento home is acceptable here.
- Use `LayoutBuilder` breakpoints so POS still works on smaller tablets; test on the smallest supported device.

## 2. Ergonomics (POS speed)
- Touch targets ≥ 48×48 dp everywhere; primary POS actions (Bayar, Simpan Bill, Kirim ke Dapur) larger (≥ 56 dp tall).
- Minimal taps for the common path: add item, adjust quantity, pay. No modal chains; modifiers open in one panel.
- Immediate feedback on every tap (ripple, state change; optional haptic). Never wait on the network for feedback.
- Overflow safety: `SafeArea`, `Expanded`/`Flexible`, `maxLines` + ellipsis on menu names, table labels, and badges; test at large font scales.

## 3. Money, Numbers, Status
- Money through `SMoneyText` (IDR formatting, `FontFeature.tabularFigures()`); Rupiah inputs through `SMoneyField` / `SNumpad` bound to integer minor units.
- Status is distinguished by color **and** label/icon, never color alone: Open, Sent to kitchen, Ready, Paid, Void/Refund, Dine-in, Takeaway, Delivery, Offline/Syncing.
- **Sync state is calm:** offline is normal operation. Show a small persistent indicator with the pending upload count; never a blocking banner. QRIS appears disabled with a short reason while offline.

## 4. `S` UI Kit (`packages/dart/ui`)
- General-purpose primitives use the `S` prefix (`SButton`, `STextField`, `SSelectField`, `SCard`, `SBadge`, `SChip`, `SSegmentedControl`, `SQuantityStepper`, `SNumpad`, `SMoneyText`, `SMoneyField`, `SDialog`, `SConfirmDialog`, `SToast`, `SSkeleton`, `SEmptyState`, `SSyncIndicator`). Prefer them over ad-hoc Material widgets in features.
- **Semi-headless:** `Widget` slots (`child`, `leading`, `trailing`, `footer`), token-based defaults with optional overrides, built-in ripple clipping, touch targets, and disabled states.
- **Pure UI:** never import app features or Riverpod providers.
- Size presets with height parity (`small` 40, `medium` 48, `large` 56 dp) so fields and buttons align in a row.
- Read colors and text styles from `Theme.of(context)` (`ColorScheme`, `TextTheme`); no hard-coded hex in features.
- Icons: `lucide_icons_flutter`.
- Every shared component has a Widgetbook story.

## 5. Async States
Every async view handles loading (skeleton shaped like the content), empty (with a next action), error (real message and retry), and data. Buttons that trigger async work show progress and disable from the same signal.

## 6. UX Writing
- Indonesian, short and direct on buttons, headers, and badges (`Tambah`, `Bayar`, `Simpan Bill`, `Habis`).
- Friendly, human phrasing in empty states, hints, and confirmations; never robotic ("Harap masukkan...", "Operasi berhasil"). Final tone follows the client's brand voice.
- Destructive or financial confirmations (void, refund, close shift) state the consequence plainly.

## 7. Anti AI Slop
- No identical repeated card skeletons, lone white form cards on empty backgrounds, or default `OutlineInputBorder` + `CircularProgressIndicator` everywhere.
- Hierarchy through layout and surface layering (`surface`, `surfaceContainerLow`, `surfaceContainer`), not decoration. On POS, clarity and speed beat ornament.
