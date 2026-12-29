<script module lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';
	import type { CardPadding } from './card.variants';

	export type CardProps = Omit<HTMLAttributes<HTMLDivElement>, 'children'> & {
		header?: Snippet;
		footer?: Snippet;
		padding?: CardPadding;
		children?: Snippet;
	};
</script>

<script lang="ts">
	import { cn } from '../../utils/cn';
	import { cardBodyVariants, cardEdgeVariants, cardVariants } from './card.variants';

	let { header, footer, padding, class: className, children, ...rest }: CardProps = $props();
</script>

<div class={cn(cardVariants(), className)} {...rest}>
	{#if header}
		<div class={cn(cardEdgeVariants({ padding }), 'border-line border-b')}>{@render header()}</div>
	{/if}
	<div class={cardBodyVariants({ padding })}>{@render children?.()}</div>
	{#if footer}
		<div class={cn(cardEdgeVariants({ padding }), 'border-line border-t')}>{@render footer()}</div>
	{/if}
</div>
