<script lang="ts">
	import type { HTMLAttributes } from 'svelte/elements';
	import IconCircleAlert from '~icons/lucide/circle-alert';
	import IconCircleCheck from '~icons/lucide/circle-check';
	import IconInfo from '~icons/lucide/info';
	import IconX from '~icons/lucide/x';
	import { cn } from '../../utils/cn';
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
</script>

<section
	{...rest}
	aria-label={labels?.region ?? 'Notifikasi'}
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
