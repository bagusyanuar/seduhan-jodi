---
description: "Svelte 5 only: runes, $props, event props, snippets, effect init rules, .svelte.ts, Vite optimizeDeps exclusion."
trigger: glob
globs: "apps/cafe/**,apps/warehouse/**,packages/web-core/**,packages/web-kit/**,packages/domain/**,packages/ui/**"
paths:
  - "apps/cafe/**"
  - "apps/warehouse/**"
  - "packages/web-core/**"
  - "packages/web-kit/**"
  - "packages/domain/**"
  - "packages/ui/**"
---

# Svelte 5 Best Practices

Svelte 5 syntax only. Patterns, examples, and the reasons: `svelte-runes` skill; open it before writing an `$effect`, a state class, or a factory that creates effects.

## 1. Runes for Reactivity
- `$state`, `$derived`, `$effect`. Never `$:` or `svelte/store`; shared state lives in a `.svelte.ts` class.
- Compute with `$derived`. `$effect` is only for side effects that leave the component (DOM, third-party library, storage), never to copy one state into another.

## 2. Component Props
- `$props()` with an explicit type. Never `export let`.

## 3. Event Handling
- Handlers are props (`onclick`). Never `on:click` or `createEventDispatcher`.

## 4. Slots vs Snippets
- `Snippet` props with `{@render children?.()}`. Never `<slot />`.

## 5. Lifecycle and Effects
- Prefer `$effect` over `onMount` / `onDestroy`; return its cleanup.
- `$effect` may only be created during component initialisation. A factory that creates effects (`createDataTable`) is called from the `<script>` of the component that owns it, never from an event handler, a `$derived`, module top level, or a `.stories.svelte` instance script. Otherwise: `effect_orphan`.

## 6. Runes Outside Components (`.svelte.ts`)
- Runes compile only in `.svelte` and `.svelte.ts` files. Use the suffix only when the file contains runes; keep pure logic in plain `.ts` so it is tested in the `server` project.

## 7. Svelte Libraries and Vite Pre-Bundling
- Every dependency that ships Svelte components or calls runes is listed in `optimizeDeps.exclude` in `vite.config.ts`. Otherwise it gets its own Svelte runtime: `effect_orphan`, or reactivity that silently stops.
