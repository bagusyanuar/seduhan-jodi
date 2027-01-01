---
name: interaction-states
description: >-
  Mandatory loading, empty, error, disabled, and focus states with @seduhan/ui (Button isLoading, Skeleton, EmptyState, Spinner). Use when wiring any TanStack Query view, submit button, or interactive control; a happy-path-only slice is not done.
---

# Interaction States

A slice that only renders its happy path — real data, no pending request, no error, never disabled — is not finished. This is the most common gap in AI-generated UI: fast to produce, looks right in the first screenshot, and breaks the moment a network request is slow, empty, or fails. This skill exists to make that gap checkable, not to restate general UX advice.

## The Four States Every Data-Bound View Needs

Keep this check order:

```svelte
{#if page.query.isError}
	<EmptyState>
		{#snippet description()}
			{page.query.error instanceof Error ? page.query.error.message : 'Terjadi kesalahan'}
		{/snippet}
	</EmptyState>
{:else if page.query.isPending}
	<Skeleton class="h-9 w-full" />
	<!-- ...repeated to roughly match the real content's row count/shape -->
{:else}
	<!-- the real DataTable -->
{/if}
```

Four states, checked in this order:

1. **Error** (`isError`) — checked first, before pending, because a query that has already failed once is not "pending" on a refetch. Surface the real error message (`error instanceof Error ? error.message : ...`), never a generic "something went wrong" that discards the actual cause — the fallback string only covers the case where the thrown value genuinely is not an `Error`.
2. **Loading** (`isPending`) — a `Skeleton` shaped like the real content (same rough height/row count as the table it is standing in for), not a centered spinner that gives no sense of the eventual layout. A spinner is for a short, unstructured wait (a button submit); a skeleton is for a structured view (a table, a list, a form about to be populated).

   **`isPending` is not the only loading state once a view has `placeholderData: keepPreviousData`.** A server-driven list (search/sort/pagination sent as query params — see the `api-integration` skill) needs `keepPreviousData` so paging/sorting/searching doesn't flash back to the skeleton on every change; the cost is that `isPending` stays `false` during that refetch, because TanStack Query is technically already showing data (the previous page's). Without a cue the table looks frozen and the search box looks broken. Pass `isFetching` to `DataTable`, which dims the body and sets `aria-busy`; a custom list does the same by hand (`opacity-60`, `aria-busy={isFetching}`).

3. **Empty** (loaded successfully, zero rows) — its own distinct state, not folded into the error branch. This is a genuinely different message ("no data yet, here's how to add one") from an error ("something failed, here's what"). `DataTable` takes this directly via `labels={{ empty: '...' }}`; a custom list/grid uses `EmptyState` the same way the error branch does, with a different `title`/`description` and, where relevant, a primary action to fix the emptiness (an "add first item" button).
4. **Populated** — the real content. This is the only branch most AI-generated slices actually implement.

## Every Submit/Async Action Needs Its Own Pending State

The Doherty Threshold: feedback within ~400ms keeps a user's attention on task; anything slower with no visible response reads as broken. `@seduhan/ui`'s `Button` has this built in: it accepts `isLoading` and an optional `loading` snippet, and wires `disabled={disabled || isLoading}` plus `aria-busy` automatically:

```svelte
<Button type="submit" variant="primary" isLoading={$submitting}>Simpan</Button>
```

**Do not hand-roll this** with `disabled={$submitting}` and an `{#if}` around a spinner icon: that loses `aria-busy` and adds a second flag to keep in sync. If the label must change while submitting, switch only the label text and still pass `isLoading`.

Buttons outside a form (delete, toggle status, approve) run a TanStack Query mutation (`feature-architecture` skill step 10) and read its state directly; the failure surfaces as a toast with the backend `message`, never silently:

```svelte
<ConfirmDialog bind:open={confirmOpen} title="Hapus menu?" consequence="Menu hilang dari semua outlet."
  confirmLabel="Hapus" tone="danger"
  onConfirm={() => mutations.remove.mutateAsync(item.id, {
    onSuccess: () => toast.success('Menu dihapus'),
    onError: (error) => toast.error(error.message)
  })} />
```

### Toast Options (`description`, `action`, `persistent`)

Use the bare `toast.success(message)` / `toast.error(message)` / `toast.info(message)` / `toast.warning(message)` when one short sentence is enough. Add options only when they earn their space:

- **`description`** — when the title alone lacks the context needed to act (e.g. which document or reason failed). Keep the title short and put the detail in `description`.
- **`action`** — for an immediate, convenient follow-up (e.g. "Urungkan" or "Lihat"). **An action on a toast must never be the only way to do something** — toasts are transient and easy to miss, so the same action must remain reachable from the page or navigation.
- **`persistent: true`** — only when the user must acknowledge a condition before moving on (e.g. lost connection or an unrecoverable background failure) and a timed dismissal would hide something they still need to see. Never use `persistent` for routine success or info feedback.

`ConfirmDialog` awaits the promise `onConfirm` returns: the confirm button shows `isLoading` while it runs, the dialog closes when it resolves, and stays open for a retry when it rejects. So return `mutateAsync` (not `mutate`, which returns nothing and closes the dialog at once) and do not close the dialog yourself.

A form's submit button keeps `isLoading={$submitting}` even though it also awaits a mutation: one loading signal per button.

**The general rule**: `disabled` and the loading indicator must read from the exact same signal. Two separately-tracked flags for "is this busy" and "is this disabled" will eventually drift out of sync — one becomes stale after a refactor and the button is clickable while a request is in flight, or permanently disabled after one fails.

## Focus State Is Not Optional

Every interactive `@seduhan/ui` component has a visible focus ring. A **custom** interactive element uses the same classes through the exported constant, never a hand-written ring:

```svelte
<script lang="ts">
	import { cn, FOCUS_RING } from '@seduhan/ui';
</script>

<a class={cn(FOCUS_RING, 'rounded-md')} href={target}>Lihat detail</a>
```

Never ship `outline-none` without a visible replacement; keyboard navigation depends on it.

## Disabled Means Perceivable, Not Hidden

The `@seduhan/ui` convention — `disabled:opacity-50 disabled:cursor-not-allowed` on `Button`/`TextField` — keeps a disabled control visible but visually receded, not removed from the layout. When a control becomes unusable for a transient reason (a dependent field not filled yet, a request in flight), disable it in place; do not conditionally unmount it. A control that disappears and reappears is harder to track than one that stays put and changes state, and it shifts every sibling element's layout.

## A Fully-Interactive Appearance Implies Real Behavior

A control with hover/focus/pressed states styled as if it works is an implicit promise that it does something. If a control cannot be wired to real behavior in the same slice, give it a `disabled` state (which `@seduhan/ui` styles distinctly) rather than a fully-interactive one.

## Check

- [ ] Any TanStack Query (or similar async) view branches on, in this order: `isError` → `isPending` → empty (loaded, zero items) → populated
- [ ] The error branch surfaces the real error message, not a hardcoded generic string
- [ ] The loading branch is a `Skeleton` shaped like the real content for a structured view, or a `Spinner`/`isLoading` button state for a short unstructured wait
- [ ] If the view uses `placeholderData: keepPreviousData`, the populated branch itself shows an `isFetching` cue (dim + `aria-busy`, and/or a small `Spinner`) — `isPending` alone misses every search/sort/page refetch
- [ ] The empty branch has its own message and, where relevant, an action to resolve it — never folded into the error branch
- [ ] Mutation buttons outside a form use `isLoading={mutation.isPending}` and show the mutation's error (toast or inline), never swallow it
- [ ] Every submit/async button uses `isLoading` (not a hand-rolled `{#if submitting}<Icon spin>{/if}`) unless the label must change text, in which case `isLoading` is still passed alongside the manual label swap
- [ ] `disabled` and the loading indicator read from the same signal, never two separately-tracked flags
- [ ] Every custom (non-`@seduhan/ui`) interactive element uses `FOCUS_RING`
- [ ] A disabled control stays mounted and visually receded, not conditionally removed from the layout
- [ ] No control carries fully-interactive styling (hover/focus/pressed) without real behavior wired to it
