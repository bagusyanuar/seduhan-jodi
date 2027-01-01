<script module lang="ts">
	export type { TabsItem, TabsProps } from './tabs.types';
</script>

<script lang="ts">
	import { Tabs as TabsPrimitive } from 'bits-ui';
	import { cn } from '../../utils/cn';
	import { DISABLED_STATE, FOCUS_RING, INSET_FOCUS_RING } from '../../utils/interactive';
	import { Badge } from '../badge';
	import type { TabsProps } from './tabs.types';

	let {
		value = $bindable(''),
		items,
		children,
		onValueChange,
		labels,
		class: className,
		...rest
	}: TabsProps = $props();

	let listRef = $state<HTMLElement | null>(null);

	const activeValue = $derived(
		items.some((item) => item.value === value)
			? value
			: (items.find((item) => !item.disabled)?.value ?? items[0]?.value ?? '')
	);

	function handleValueChange(next: string): void {
		value = next;
		onValueChange?.(next);
	}

	$effect(() => {
		const list = listRef;
		const current = activeValue;
		void items;
		if (!list || !current) return;

		const triggers = list.querySelectorAll<HTMLElement>('[role="tab"]');
		const activeTrigger = Array.from(triggers).find((el) => el.dataset.value === current);
		if (!activeTrigger) return;

		const listRect = list.getBoundingClientRect();
		const triggerRect = activeTrigger.getBoundingClientRect();

		if (triggerRect.left < listRect.left) {
			list.scrollLeft += Math.floor(triggerRect.left - listRect.left);
		} else if (triggerRect.right > listRect.right) {
			list.scrollLeft += Math.ceil(triggerRect.right - listRect.right);
		}
	});
</script>

<TabsPrimitive.Root
	{...rest}
	bind:value={() => activeValue, handleValueChange}
	activationMode="automatic"
	class={cn('flex min-w-0 flex-col', className)}
>
	<TabsPrimitive.List
		bind:ref={listRef}
		aria-label={labels?.list}
		class="border-line gap-loose flex items-center overflow-x-auto border-b"
	>
		{#each items as item (item.value)}
			<TabsPrimitive.Trigger
				value={item.value}
				disabled={item.disabled}
				class={cn(
					'gap-tight py-control-y text-ink-muted relative inline-flex shrink-0 cursor-pointer items-center rounded-sm text-sm font-medium whitespace-nowrap transition-colors',
					'data-[state=active]:text-ink not-disabled:data-[state=inactive]:hover:text-ink',
					'after:bg-brand-solid after:pointer-events-none after:absolute after:inset-x-0 after:bottom-0 after:h-0.5 after:opacity-0 data-[state=active]:after:opacity-100',
					INSET_FOCUS_RING,
					'focus-visible:ring-inset',
					DISABLED_STATE
				)}
			>
				<span>{item.label}</span>
				{#if item.count !== undefined}
					<Badge tone="neutral">{item.count}</Badge>
				{/if}
			</TabsPrimitive.Trigger>
		{/each}
	</TabsPrimitive.List>

	{#each items as item (item.value)}
		{#if activeValue === item.value}
			<TabsPrimitive.Content value={item.value} class={cn('pt-loose rounded-sm', FOCUS_RING)}>
				{@render children(item.value)}
			</TabsPrimitive.Content>
		{/if}
	{/each}
</TabsPrimitive.Root>
