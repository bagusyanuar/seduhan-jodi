<script module lang="ts">
	export type { NavIcon, NavItem, SidebarProps } from './sidebar.types';
</script>

<script lang="ts">
	import { cn } from '../../utils/cn';
	import SidebarLink from './SidebarLink.svelte';
	import type { SidebarProps } from './sidebar.types';

	let {
		items,
		currentPath,
		brand,
		collapsed = false,
		labels = { navigation: 'Navigasi utama' },
		class: className,
		...rest
	}: SidebarProps = $props();

	const uid = $props.id();

	/** Items without children sit together at the top; each item with children is a labelled group. */
	const flat = $derived(items.filter((item) => item.children === undefined));
	const groups = $derived(items.filter((item) => item.children !== undefined));
</script>

<nav
	aria-label={labels.navigation}
	class={cn('bg-sidebar gap-loose flex h-full flex-col', className)}
	{...rest}
>
	<div class={cn('px-compact flex min-h-16 items-center', collapsed && 'justify-center')}>
		{@render brand()}
	</div>
	<div class="gap-loose px-compact flex flex-1 flex-col overflow-y-auto pb-4">
		{#if flat.length > 0}
			<ul class="flex flex-col gap-1">
				{#each flat as item (item.href)}
					<li><SidebarLink {item} {currentPath} {collapsed} /></li>
				{/each}
			</ul>
		{/if}
		{#each groups as group, index (group.label)}
			<div class="flex flex-col gap-1">
				{#if collapsed}
					<hr class="border-line mx-2 my-1" aria-hidden="true" />
					<p id="{uid}-group-{index}" class="sr-only">{group.label}</p>
				{:else}
					<p id="{uid}-group-{index}" class="text-ink-muted px-compact py-1 text-sm font-medium">
						{group.label}
					</p>
				{/if}
				<ul class="flex flex-col gap-1" aria-labelledby="{uid}-group-{index}">
					{#each group.children ?? [] as child (child.href)}
						<li><SidebarLink item={child} {currentPath} {collapsed} /></li>
					{/each}
				</ul>
			</div>
		{/each}
	</div>
</nav>
