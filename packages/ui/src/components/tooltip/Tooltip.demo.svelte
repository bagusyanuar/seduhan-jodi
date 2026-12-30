<script lang="ts">
	import IconInfo from '~icons/lucide/info';
	import { Button } from '../button';
	import Tooltip from './Tooltip.svelte';
	import type { TooltipProps } from './tooltip.types';

	/** Harness for the test and the stories. */
	let {
		content = 'Stok dihitung dari semua lokasi',
		...props
	}: Partial<Omit<TooltipProps, 'children'>> = $props();
</script>

<div class="p-16">
	<Tooltip {content} {...props}>
		{#snippet children({ props: triggerProps })}
			<Button {...triggerProps} size="icon" variant="ghost" aria-label="Info stok">
				<IconInfo class="size-4" aria-hidden="true" />
			</Button>
		{/snippet}
	</Tooltip>
</div>
