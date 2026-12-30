<script lang="ts">
	import type { HTMLAttributes } from 'svelte/elements';
	import IconCircleAlert from '~icons/lucide/circle-alert';
	import IconCircleCheck from '~icons/lucide/circle-check';
	import IconInfo from '~icons/lucide/info';
	import IconX from '~icons/lucide/x';
	import { cn } from '../../utils/cn';
	import { TOASTER_ATTRIBUTE } from '../../utils/floating';
	import { INSET_FOCUS_RING } from '../../utils/interactive';
	import { getToasts, toast } from './toast.svelte';
	import { toastIconVariants, toastVariants } from './toast.variants';

	/** Mounted once in the root layout. */
	let {
		labels,
		class: className,
		...rest
	}: Omit<HTMLAttributes<HTMLElement>, 'children'> & {
		labels?: { region?: string; close?: string };
	} = $props();

	const items = $derived(getToasts());

	let section: HTMLElement | undefined = $state();
	let hovered = false;
	let focused = false;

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
	class={cn(
		'gap-cozy pointer-events-none fixed right-4 bottom-4 z-60 flex w-[min(24rem,calc(100vw-2rem))] flex-col',
		className
	)}
>
	{#each items as item (item.id)}
		<div
			class={toastVariants({ tone: item.tone })}
			role={item.tone === 'error' ? 'alert' : 'status'}
		>
			{#if item.tone === 'error'}
				<IconCircleAlert class={toastIconVariants({ tone: item.tone })} aria-hidden="true" />
			{:else if item.tone === 'success'}
				<IconCircleCheck class={toastIconVariants({ tone: item.tone })} aria-hidden="true" />
			{:else}
				<IconInfo class={toastIconVariants({ tone: item.tone })} aria-hidden="true" />
			{/if}
			<p class="text-ink min-w-0 flex-1">{item.message}</p>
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
