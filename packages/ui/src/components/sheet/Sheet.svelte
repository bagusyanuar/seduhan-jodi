<script module lang="ts">
	export type { SheetProps } from './sheet.types';
	export type { SheetSide, SheetSize } from './sheet.variants';
</script>

<script lang="ts">
	import { Dialog as DialogPrimitive } from 'bits-ui';
	import IconX from '~icons/lucide/x';
	import { cn } from '../../utils/cn';
	import { guardToasterInteractOutside } from '../../utils/floating';
	import { Button } from '../button';
	import type { SheetProps } from './sheet.types';
	import { sheetVariants } from './sheet.variants';

	let {
		open = $bindable(false),
		title,
		description,
		side,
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
	}: SheetProps = $props();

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
			class={cn(sheetVariants({ side, size }), className)}
		>
			<div
				class="border-line gap-cozy p-surface flex shrink-0 items-start justify-between border-b"
			>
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
				<div class="p-surface text-ink min-h-0 flex-1 overflow-y-auto text-sm">
					{@render children()}
				</div>
			{/if}
			{#if footer}
				<div class="border-line gap-cozy p-surface flex shrink-0 flex-wrap justify-end border-t">
					{@render footer()}
				</div>
			{/if}
		</DialogPrimitive.Content>
	</DialogPrimitive.Portal>
</DialogPrimitive.Root>
