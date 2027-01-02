<script module lang="ts">
	export type { DialogProps } from './dialog.types';
</script>

<script lang="ts">
	import { Dialog as DialogPrimitive } from 'bits-ui';
	import IconX from '~icons/lucide/x';
	import { cn } from '../../utils/cn';
	import { guardToasterInteractOutside } from '../../utils/floating';
	import { Button } from '../button';
	import type { DialogProps } from './dialog.types';
	import { dialogVariants } from './dialog.variants';

	let {
		open = $bindable(false),
		title,
		description,
		size,
		children,
		footer,
		onOpenChange,
		onInteractOutside,
		closeDisabled = false,
		escapeKeydownBehavior = 'close',
		interactOutsideBehavior = 'close',
		labels,
		class: className,
		...rest
	}: DialogProps = $props();

	const closeLabel = $derived(labels?.close ?? 'Tutup');
</script>

<!-- Focus trap, Escape, scroll lock, and focus return come from bits-ui. -->
<DialogPrimitive.Root bind:open {onOpenChange}>
	<DialogPrimitive.Portal>
		<DialogPrimitive.Overlay class="bg-overlay fixed inset-0 z-50" />
		<DialogPrimitive.Content
			{...rest}
			escapeKeydownBehavior={closeDisabled ? 'ignore' : escapeKeydownBehavior}
			interactOutsideBehavior={closeDisabled ? 'ignore' : interactOutsideBehavior}
			onInteractOutside={guardToasterInteractOutside(onInteractOutside)}
			class={cn(dialogVariants({ size }), className)}
		>
			<div class="gap-cozy flex items-start justify-between">
				<div class="flex min-w-0 flex-col gap-1">
					<DialogPrimitive.Title class="text-ink text-lg font-medium">
						{title}
					</DialogPrimitive.Title>
					{#if description}
						<DialogPrimitive.Description class="text-ink-muted text-sm">
							{description}
						</DialogPrimitive.Description>
					{/if}
				</div>
				<DialogPrimitive.Close>
					{#snippet child({ props })}
						<Button
							{...props}
							disabled={closeDisabled}
							variant="ghost"
							size="icon"
							class="-mt-1 -mr-2"
							aria-label={closeLabel}
						>
							<IconX class="size-4" aria-hidden="true" />
						</Button>
					{/snippet}
				</DialogPrimitive.Close>
			</div>
			{#if children}
				<div class="text-ink text-sm">{@render children()}</div>
			{/if}
			{#if footer}
				<div class="gap-cozy flex flex-wrap justify-end">{@render footer()}</div>
			{/if}
		</DialogPrimitive.Content>
	</DialogPrimitive.Portal>
</DialogPrimitive.Root>
