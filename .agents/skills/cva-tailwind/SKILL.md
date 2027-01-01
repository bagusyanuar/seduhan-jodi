---
name: cva-tailwind
description: >-
  Build or change a styled component in packages/ui with class-variance-authority and cn(): file
  layout, variants, shared focus and disabled classes, tokens only. Use when adding a component or
  a variant to @seduhan/ui (Button, Badge, Alert, ...).
---

# CVA Components in `packages/ui`

Apps never define variants; a missing look is added here (`svelte-architecture.md` section 6). Tokens and roles: `svelte-tailwind.md`. Component contracts: `docs/architecture/web-foundation.md` section 6 and `docs/architecture/ui-form-inputs.md`; read the component's section before adding a prop.

**Copy an existing component, not an example from memory.** Reference: `packages/ui/src/components/button/`.

## Files
```text
src/components/<name>/
  <name>.variants.ts        cva definitions and variant types, no Svelte
  <name>.types.ts           props type, when it is long or imported elsewhere
  <Name>.svelte             the component
  index.ts                  exports
  <Name>.stories.svelte     story
  <Name>.svelte.spec.ts     behavior test, when it has behavior
```
Add `export * from './components/<name>'` to `src/index.ts`.

## Rules
- Merge classes with `cn()` from `src/utils`, the caller's `class` last: `cn(buttonVariants({ variant, size }), className)`. A new spacing token is also added to `SPACING_TOKENS` in `cn.ts`, or overrides silently lose.
- Focus, invalid, and disabled looks come from `FOCUS_RING`, `INSET_FOCUS_RING`, `FIELD_FOCUS_RING`, `FIELD_INVALID`, `CONTROL_FIELD_FOCUS_RING`, `CONTROL_FIELD_INVALID`, and `DISABLED_STATE` in `src/utils/interactive.ts`. Never write a ring by hand.
- Color roles only (`bg-brand-solid`, `text-ink`), never a palette class (`bg-slate-900`) or a hex value. Text on a fill uses its `-fg` role.
- Density tokens for padding and gaps (`px-control-x`, `p-compact`, `gap-tight`).
- Set `defaultVariants` to the quiet look when a default makes sense: `Button` defaults to `secondary`, so `primary` is a choice. When the caller must decide, make the prop required instead (`Typography` `variant`).
- Spread `...rest`, and place attributes the component must control (`disabled`, `aria-busy`) after it.
- Behavior (focus trap, listbox, popover) comes from `bits-ui`.
