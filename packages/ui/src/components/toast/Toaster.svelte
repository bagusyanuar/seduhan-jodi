<script module lang="ts">
	import type { HTMLAttributes } from 'svelte/elements';
	import type { ToasterPosition } from './toast.variants';

	export type ToasterProps = Omit<HTMLAttributes<HTMLElement>, 'children'> & {
		labels?: { region?: string; close?: string };
		position?: ToasterPosition;
		max?: number;
	};
</script>

<script lang="ts">
	import IconCircleAlert from '~icons/lucide/circle-alert';
	import IconCircleCheck from '~icons/lucide/circle-check';
	import IconInfo from '~icons/lucide/info';
	import IconTriangleAlert from '~icons/lucide/triangle-alert';
	import IconX from '~icons/lucide/x';
	import { cn } from '../../utils/cn';
	import { TOASTER_ATTRIBUTE } from '../../utils/floating';
	import { INSET_FOCUS_RING } from '../../utils/interactive';
	import { Button } from '../button';
	import { TOAST_MAX_VISIBLE, type ToastItem } from './toast.queue';
	import { getToasts, setToastMax, toast } from './toast.svelte';
	import { toasterVariants, toastIconVariants, toastVariants } from './toast.variants';

	/** Mounted once in the root layout. */
	let {
		labels,
		position = 'bottom-right',
		max = TOAST_MAX_VISIBLE,
		class: className,
		...rest
	}: ToasterProps = $props();

	const items = $derived(getToasts());

	let section: HTMLElement | undefined = $state();
	let hovered = false;
	let focused = false;
	let lastNewestId = 0;

	$effect(() => {
		setToastMax(max);
	});

	// When a new toast enters, scroll the region so the newest toast is in view.
	$effect(() => {
		const newest = items.at(-1);
		if (!newest) {
			lastNewestId = 0;
			return;
		}
		if (newest.id === lastNewestId) return;
		lastNewestId = newest.id;
		const el = section?.querySelector(`[data-toast-id="${newest.id}"]`);
		if (el instanceof HTMLElement) {
			el.scrollIntoView({ block: 'nearest' });
		}
	});

	function sync(): void {
		if (hovered || focused) toast.pause();
		else toast.resume();
	}

	// A removed toast may have held the focus, and not every browser fires focusout for it, so
	// focus is checked again whenever the list changes. With no toast left, nothing is hovered.
	$effect(() => {
		if (items.length === 0) hovered = false;
		focused = section?.contains(document.activeElement) ?? false;
		sync();
	});

	function handleFocusOut(event: FocusEvent & { currentTarget: HTMLElement }): void {
		const next = event.relatedTarget;
		focused = next instanceof Node && event.currentTarget.contains(next);
		sync();
	}

	function handleAction(item: ToastItem): void {
		if (!item.action) return;
		const onClick = item.action.onClick;
		toast.dismiss(item.id);
		onClick();
	}
</script>

<!-- A live region that exists before its toasts, so screen readers announce new ones. -->
<section
	bind:this={section}
	{...rest}
	{...{ [TOASTER_ATTRIBUTE]: '' }}
	aria-label={labels?.region ?? 'Notifikasi'}
	aria-live="polite"
	onpointerenter={() => {
		hovered = true;
		sync();
	}}
	onpointerleave={() => {
		hovered = false;
		sync();
	}}
	onfocusin={() => {
		focused = true;
		sync();
	}}
	onfocusout={handleFocusOut}
	class={cn(toasterVariants({ position }), className)}
>
	{#each items as item (item.id)}
		<div
			data-toast-id={item.id}
			class={toastVariants({ tone: item.tone })}
			role={item.tone === 'error' || item.tone === 'warning' ? 'alert' : 'status'}
		>
			{#if item.tone === 'error'}
				<IconCircleAlert class={toastIconVariants({ tone: item.tone })} aria-hidden="true" />
			{:else if item.tone === 'warning'}
				<IconTriangleAlert class={toastIconVariants({ tone: item.tone })} aria-hidden="true" />
			{:else if item.tone === 'success'}
				<IconCircleCheck class={toastIconVariants({ tone: item.tone })} aria-hidden="true" />
			{:else}
				<IconInfo class={toastIconVariants({ tone: item.tone })} aria-hidden="true" />
			{/if}
			<div class="gap-tight flex min-w-0 flex-1 flex-col">
				<p class={cn('text-ink', item.description && 'font-medium')}>{item.message}</p>
				{#if item.description}
					<p class="text-ink-muted">{item.description}</p>
				{/if}
				{#if item.action}
					<div class="mt-1">
						<Button variant="secondary" size="sm" onclick={() => handleAction(item)}>
							{item.action.label}
						</Button>
					</div>
				{/if}
			</div>
			<button
				type="button"
				class={cn(
					'text-ink-muted hover:bg-surface-muted hover:text-ink -my-1 -mr-1 inline-flex size-6 shrink-0 cursor-pointer items-center justify-center rounded-md transition-colors',
					INSET_FOCUS_RING
				)}
				aria-label={labels?.close ?? 'Tutup'}
				onclick={() => toast.dismiss(item.id)}
			>
				<IconX class="size-3.5" aria-hidden="true" />
			</button>
		</div>
	{/each}
</section>
