<script module lang="ts">
	export type { TooltipProps } from './tooltip.types';
	/** Delay before the tooltip opens (docs/architecture/web-foundation.md section 6.3). */
	export const TOOLTIP_DELAY_MS = 300;
</script>

<script lang="ts">
	import { Tooltip as TooltipPrimitive } from 'bits-ui';
	import { cn } from '../../utils/cn';
	import { FLOATING_SURFACE } from '../../utils/floating';
	import type { TooltipProps } from './tooltip.types';

	let {
		content,
		children,
		side = 'top',
		disabled = false,
		class: className,
		...rest
	}: TooltipProps = $props();
</script>

<TooltipPrimitive.Provider delayDuration={TOOLTIP_DELAY_MS}>
	<TooltipPrimitive.Root {disabled}>
		<TooltipPrimitive.Trigger>
			{#snippet child({ props })}
				{@render children({ props })}
			{/snippet}
		</TooltipPrimitive.Trigger>
		<TooltipPrimitive.Portal>
			<TooltipPrimitive.Content
				{...rest}
				{side}
				sideOffset={6}
				class={cn(FLOATING_SURFACE, 'z-50 max-w-xs px-2 py-1 text-sm', className)}
			>
				{content}
			</TooltipPrimitive.Content>
		</TooltipPrimitive.Portal>
	</TooltipPrimitive.Root>
</TooltipPrimitive.Provider>
