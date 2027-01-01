---
description: Visual design principles (anti AI slop) for the backoffice and shared UI. Roles over palette, restraint, dark mode, focus states, no dashed borders or decorative monospace.
trigger: glob
globs: "apps/warehouse/**/*.svelte,apps/warehouse/**/*.css,apps/warehouse/**/*.variants.ts,apps/cafe/**/*.svelte,apps/cafe/**/*.css,apps/cafe/**/*.variants.ts,packages/ui/**/*.svelte,packages/ui/**/*.css,packages/ui/**/*.variants.ts,packages/design-tokens/**"
paths:
  - "apps/warehouse/**/*.svelte"
  - "apps/warehouse/**/*.css"
  - "apps/warehouse/**/*.variants.ts"
  - "apps/cafe/**/*.svelte"
  - "apps/cafe/**/*.css"
  - "apps/cafe/**/*.variants.ts"
  - "packages/ui/**/*.svelte"
  - "packages/ui/**/*.css"
  - "packages/ui/**/*.variants.ts"
  - "packages/design-tokens/**"
---

# Design System (Anti AI Slop)

Tokens and class rules: `svelte-tailwind.md`. The backoffice is a dense, data-heavy ERP used all day by office staff: clarity and calm beat decoration.

> The warehouse primary color is chosen (petrol, `docs/architecture/web-foundation.md` K4); logos and the cafe palette are pending. These principles apply to every brand; a palette plugs into the `brand-*` roles through its seed. The same token source feeds Flutter (ADR-0003).

## 1. No Generic Defaults
- Not every card is `bg-white p-4 shadow-md text-gray-800`. Use roles, density tokens, and `packages/ui` primitives.
- **One brand color**, used sparingly for primary actions and active state. Neutrals carry the rest.
- **`accent-*` is not a second primary.** Use it only for non-interactive highlights (illustrations, empty-state icons, a highlighted figure), never for buttons, links, status, or charts.
- **Semantic hues are fixed:** success, warning, danger, info. Never decorative.
- **Charts** use the fixed `chart-1` … `chart-6` ramp, never per-chart hand-picked colors, and never borrow a chart hue for a button.
- **No dashed or dotted borders** (`border-dashed`, `border-dotted`), including empty states and upload zones. Use a solid hairline (`border-line`) with a subtle surface.
- **No decorative `font-mono`** on badges, pills, labels, or titles.
- **Restrained copy:** no em-dash-heavy, repetitive LLM-style phrasing in UI text, placeholders, or comments. UI copy is Indonesian, short and direct.

## 2. Depth & Surfaces
- Two levels: canvas and card. Nesting is allowed once, downward in weight.
- Depth comes from the hairline border, not lift. Pronounced shadows only for floating surfaces.
- Glassmorphism and gradients are not part of this style.

## 3. Interaction
- Every interactive element has hover, active, disabled, and **`focus-visible`** states. Never remove the outline without a visible replacement (`FOCUS_RING` for buttons/links/non-field controls, or the border + glow constants `FIELD_FOCUS_RING` / `CONTROL_FIELD_FOCUS_RING` for form fields).
- Disabled controls stay mounted and visually receded.
- Every data-bound view handles error, loading, empty, and populated states (`interaction-states` skill).

## 4. Dark Mode
- First-class: roles carry both values, so components support dark mode by construction. A hand-written light/dark pair is a bug.

## 5. ERP-Specific
- Tables are the main surface: comfortable row density, sticky headers for long lists, right-aligned `tabular-nums` for money and quantities, clear status badges.
- Money is always formatted as IDR at display time; never show raw minor units.
- Destructive or financial actions (void, delete, post journal, close period) require confirmation that states the consequence.

_If a screen looks like a generic 2018 Bootstrap dashboard, rethink it._
