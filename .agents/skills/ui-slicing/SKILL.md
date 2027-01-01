---
name: ui-slicing
description: >-
  Slice a web page or component so it is easy to use and consistent: one primary action, grouping
  and spacing with density tokens, target sizes, type scale, alignment, and page-level layout with
  @seduhan/ui. Use when laying out a page, placing or grouping controls, picking a spacing value or
  text size, or building a common control (search, filter, confirm-delete, pagination).
---

# UI Slicing

How to arrange `@seduhan/ui` components. Token values: `svelte-tailwind.md`. Look and tone: `design-system.md`. Shell, grid, and semantic HTML: `backoffice-layout.md`. Loading, empty, and error states: `interaction-states` skill. Component props and variants come from `packages/ui/src/components/<name>/`; read them instead of guessing.

## 1. Actions: One Primary (Hick, Von Restorff)
- At most one `variant="primary"` button per view or section (card, dialog, toolbar). The others are `secondary` (the default when `variant` is omitted) or `ghost`. Wanting a second primary means the section has two goals: split it.
- `danger` is for the confirming button of a destructive action, normally through `ConfirmDialog`, not for the button that opens it.
- Footer rows: cancel (`ghost` or `secondary`) next to the one primary, `gap-cozy justify-end`. Never two filled buttons side by side.
- Rare or secondary actions go in a `DropdownMenu`, not in one more visible button.

## 2. Grouping Is Spacing (Gestalt)
- Related items get the smaller token, unrelated groups the larger one: `gap-tight` < `gap-cozy` < `gap-loose` < `p-surface`. A border (`border-line`) separates groups when space alone is not enough.
- Use the token, not a raw utility with the same value (`gap-tight`, not `gap-1.5`): a density change must reach every screen.
- `Card` owns its padding (`padding`: `surface`, `compact`, `none`) and the line under `header` and above `footer`. Set the prop; do not fight it with `pt-0` or `pb-0`.
- Options that form one control share one container. Use `RadioGroup` or `Select` before building a segmented toggle.
- Siblings with the same role use the same component, variant, and size.

## 3. Target Size (Fitts)
- Icon-only buttons use `Button size="icon"` (36px) with an `aria-label`. Nothing clickable is smaller than `size-8`.
- A bare text link gets invisible padding that does not move it: `-m-1.5 p-1.5`.
- A trigger inside a package component that is too small is fixed in `packages/ui`, never worked around in the app.

## 4. Type and Hierarchy
- Pick a `Typography` variant by meaning: `title`, `heading`, `subheading`, `body`, `muted`, `label`. No arbitrary sizes, nothing below `text-sm`.
- Neighboring levels differ by weight or color as well as size; a one-step size change alone is easy to miss.
- A primary button already stands out by its fill. Do not also enlarge it.
- Before writing a height or padding by hand, check the component's `size` variants and the density tokens.

## 5. Layout
- Every gap between sections comes from an explicit value: a token, a grid gutter, or `mt-auto` inside the same flex container. A gap that depends on `position: fixed` or on the height of neighboring content breaks on another screen size.
- Dense pages (lists, dashboards) are read from the left edge: most important column, label, and word first.
- Items read as one group share an alignment edge. Break it only for a known convention, such as a centered heading above a left-aligned login form.
- Page-level content (footer, legal text) is a sibling of the page's columns, not nested in one of them.
- Unequal columns are fine when contrast or content carries the balance. Do not force fixed ratios on responsive containers.
- Forms and main actions sit in the predictable place, not in a "more interesting" one.

## 6. Use the Familiar Pattern (Jakob)
- For search, filter, confirm-delete, pagination, and sorting, look first in `@seduhan/ui` (`SearchField`, `ConfirmDialog`, `DataTable`, `DataTablePagination`) and then at existing pages of the same app. Copy the established arrangement.
- A control that looks interactive works. If its behavior is not built yet, leave it out or disable it.

## Check
- [ ] At most one `primary` button per section; rare actions in a `DropdownMenu`
- [ ] Spacing uses density tokens; no raw utility with the same value as a token
- [ ] No padding override at a `Card` edge where the `padding` prop does the job
- [ ] No target smaller than `size-8`; icon-only buttons have an `aria-label`
- [ ] Text uses `Typography` variants, nothing below `text-sm`
- [ ] Section gaps hold at every viewport size; groups share an alignment edge
- [ ] Common controls reuse the package component and the app's existing arrangement
- [ ] Every control that looks interactive works
