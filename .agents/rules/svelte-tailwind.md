---
description: Tailwind v4 and design tokens for the backoffice and packages/ui. Semantic color roles, density tokens, type and icon scale, radius, shadow, motion, cn/cva.
trigger: glob
globs: "apps/warehouse/**/*.svelte,apps/warehouse/**/*.css,apps/warehouse/**/*.variants.ts,apps/cafe/**/*.svelte,apps/cafe/**/*.css,apps/cafe/**/*.variants.ts,packages/ui/**/*.svelte,packages/ui/**/*.css,packages/ui/**/*.variants.ts,packages/ui/src/utils/**"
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
  - "packages/ui/src/utils/**"
---

# Tailwind v4 & Design Tokens

Principles: `design-system.md`. Component variants: `cva-tailwind` skill.

## 1. Configuration
- **No `tailwind.config.js`.** Tokens live in CSS: `packages/ui/src/theme.css` (`@theme`), imported by the backoffice's root stylesheet. A token that is not there does not exist; adding one is a CSS edit.
- Color tokens are generated from the shared design token source so Svelte and Flutter stay in sync (ADR-0003). Do not hand-edit generated token blocks.
- `prettier-plugin-tailwindcss` with `tailwindFunctions: ['cva', 'cn']` so classes inside `cva()`/`cn()` are sorted too.

## 2. Color Comes From Roles
Never write a raw palette class (`bg-white`, `text-slate-900`) or a hex literal. Roles already carry their dark-mode value, so a role needs no `dark:` pair.

| Group | Roles |
|---|---|
| Surfaces | `canvas`, `surface`, `surface-subtle`, `surface-muted`, `surface-raised`, `surface-overlay` |
| Text | `ink`, `ink-muted`, `ink-subtle`, `ink-disabled`, `ink-inverse` |
| Borders | `line`, `line-subtle`, `line-strong` |
| Brand | `brand-solid`, `brand-solid-hover`, `brand-fg`, `brand-surface`, `brand-line` |
| Accent | `accent-solid`, `accent-fg`, `accent-surface`, `accent-line` (optional second brand color, no hover because it is never interactive; same as `brand-*` when the brand has none) |
| Status | `danger-*`, `success-*`, `warning-*`, `info-*` (`solid`, `fg`, `surface`, `line`, `text`). All colored text uses `<tone>-text` (at least 4.5:1 on `<tone>-surface`, `surface`, and `canvas`). `<tone>-solid` is a fill (button, dot, large icon) and never a text color: on a light canvas `warning-solid` is 2.1:1 |
| Other | `sidebar`, `sidebar-active`, `overlay`, `focus-ring`, `chart-1` … `chart-6` |

> The warehouse brand seed is petrol (`#155e75`, zinc-like neutral; `docs/architecture/web-foundation.md` K4). A brand without a chosen identity starts from the neutral placeholder seed (`packages/design-tokens/tokens/brands/<brand>.json`); never hard-code a guess. A new brand color is a seed change, never a component change (`docs/architecture/web-foundation.md` section 5.6).

## 3. Density Tokens
Use these over raw spacing when one fits:

| Utility | Value | Use for |
|---|---|---|
| `gap-tight` | 6px | Icon-to-label gap inside a control |
| `gap-cozy` | 8px | Default gap between siblings |
| `gap-loose` | 12px | Form field stacks, list rows |
| `px-control-x` | 16px | Button/input horizontal padding |
| `py-control-y` | 8px | Button/input vertical padding |
| `p-compact` | 12px | Dense rows, menu items, popovers |
| `p-surface` | 24px | Card and dialog padding |

Page padding (`p-6 lg:p-8`) belongs to the app shell, never to a page component.

## 4. Typography, Icons, Shape, Motion
- **`text-sm` is the floor** for UI text; hierarchy comes from weight (`font-medium` vs `font-semibold`, never `font-bold`) and a restrained size scale from the `Typography` component. No arbitrary `text-[13px]`.
- Large headings use `tracking-tight`. Font: the theme sans (Inter). `font-mono` only for code and numeric tabular alignment.
- **Icons:** `unplugin-icons` (`~icons/<collection>/<icon>`). `size-4` next to text, `size-3.5` in tight contexts, `size-8`+ only at avatar scale.
- **Radius:** `rounded-md` for controls, `rounded-lg` for containers, `rounded-full` for circles.
- **Shadow:** almost none. Depth comes from a `line` hairline border; only floating surfaces (popover, dropdown, dialog) get a real shadow.
- **Motion:** short (150–200ms), linear or ease-out, animate color and opacity rather than layout.
- **Color discipline:** neutral variants carry no fill. A filled background means a primary or danger action, never "make it feel important".
- Numbers in tables (money, quantities) are right-aligned with `tabular-nums`.

## 5. Writing Classes
- Utilities in markup; no `@apply`. Repeated class lists become a component in `packages/ui`.
- `<style>` blocks only for third-party overrides or animations utilities cannot express.
- Conditional classes through `cn()` (`clsx` + `tailwind-merge`); component variants through `cva()` in `<name>.variants.ts`.
- Arbitrary values only when no token fits (`p-[8px]` is wrong; `p-2` exists).
- v4 syntax: important at the end (`font-bold!`), CSS variables in parentheses (`bg-(--my-var)`), negative arbitrary values with the sign inside (`z-[-1]`). v4 shadow/radius scales are shifted one step from v3.
