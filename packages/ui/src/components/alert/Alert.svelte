<script module lang="ts">
	export type { AlertLabels, AlertProps, AlertTone } from './alert.types';
</script>

<script lang="ts">
	import IconCircleCheck from '~icons/lucide/circle-check';
	import IconCircleX from '~icons/lucide/circle-x';
	import IconInfo from '~icons/lucide/info';
	import IconTriangleAlert from '~icons/lucide/triangle-alert';
	import IconX from '~icons/lucide/x';
	import { cn } from '../../utils/cn';
	import { INSET_FOCUS_RING } from '../../utils/interactive';
	import type { AlertProps, AlertTone } from './alert.types';
	import { alertVariants } from './alert.variants';

	let {
		tone = 'info',
		title,
		children,
		action,
		live = false,
		onDismiss,
		labels,
		class: className,
		...rest
	}: AlertProps = $props();

	const toneTextClass: Record<AlertTone, string> = {
		info: 'text-info-text',
		success: 'text-success-text',
		warning: 'text-warning-text',
		danger: 'text-danger-text'
	};

	const role = $derived.by(() => {
		if (!live) return undefined;
		return tone === 'danger' || tone === 'warning' ? 'alert' : 'status';
	});
	const dismissLabel = $derived(labels?.dismiss ?? 'Tutup');
</script>

<div {role} class={cn(alertVariants({ tone }), className)} {...rest}>
	<span class={cn('mt-0.5 flex shrink-0 items-center', toneTextClass[tone])} aria-hidden="true">
		{#if tone === 'success'}
			<IconCircleCheck class="size-4" />
		{:else if tone === 'warning'}
			<IconTriangleAlert class="size-4" />
		{:else if tone === 'danger'}
			<IconCircleX class="size-4" />
		{:else}
			<IconInfo class="size-4" />
		{/if}
	</span>

	<div class="gap-tight flex min-w-0 flex-1 flex-col">
		{#if title}
			<p class={cn('text-sm font-medium', toneTextClass[tone])}>{title}</p>
		{/if}
		{#if children}
			<div class="text-ink text-sm">
				{@render children()}
			</div>
		{/if}
		{#if action}
			<div class="mt-1">
				{@render action()}
			</div>
		{/if}
	</div>

	{#if onDismiss}
		<button
			type="button"
			aria-label={dismissLabel}
			onclick={onDismiss}
			class={cn(
				'text-ink-muted hover:text-ink flex size-6 shrink-0 cursor-pointer items-center justify-center rounded-md transition-colors',
				INSET_FOCUS_RING
			)}
		>
			<IconX class="size-4" aria-hidden="true" />
		</button>
	{/if}
</div>
