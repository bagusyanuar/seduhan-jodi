<script module lang="ts">
	export type {
		DescriptionListColumns,
		DescriptionListItem,
		DescriptionListProps,
		DescriptionListSpan
	} from './description-list.types';
</script>

<script lang="ts">
	import { cn } from '../../utils/cn';
	import type { DescriptionListProps, DescriptionListSpan } from './description-list.types';
	import { descriptionListSpanVariants, descriptionListVariants } from './description-list.variants';

	let {
		items,
		columns = 2,
		labels,
		class: className,
		...rest
	}: DescriptionListProps = $props();

	const emptyLabel = $derived(labels?.empty ?? '-');

	function resolveSpan(span?: DescriptionListSpan): DescriptionListSpan {
		const requested = span ?? 1;
		return requested > columns ? columns : requested;
	}
</script>

<dl class={cn(descriptionListVariants({ columns }), className)} {...rest}>
	{#each items as item (item.label)}
		<div class={descriptionListSpanVariants({ span: resolveSpan(item.span) })}>
			<dt class="text-ink-muted text-sm">{item.label}</dt>
			<dd class={cn('text-ink min-w-0 text-sm break-words', item.numeric && 'tabular-nums')}>
				{#if item.content}
					{@render item.content()}
				{:else if item.value === null || item.value === undefined || item.value === ''}
					{emptyLabel}
				{:else}
					{item.value}
				{/if}
			</dd>
		</div>
	{/each}
</dl>
