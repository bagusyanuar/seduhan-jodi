<script lang="ts">
	import { cn } from '../../utils/cn';
	import type { TriggerProps } from '../dropdown-menu/dropdown-menu.types';
	import { Tooltip } from '../tooltip';
	import { isCurrentPath } from './sidebar.paths';
	import type { NavItem } from './sidebar.types';
	import { sidebarLinkVariants } from './sidebar.variants';

	let {
		item,
		currentPath,
		collapsed = false
	}: { item: NavItem; currentPath: string; collapsed?: boolean } = $props();

	const current = $derived(isCurrentPath(item.href, currentPath));
	const Icon = $derived(item.icon);
</script>

{#snippet link(triggerProps: TriggerProps = {})}
	<!-- The app owns the URL: it is an internal route of the SPA. -->
	<!-- eslint-disable svelte/no-navigation-without-resolve -->
	<a
		{...triggerProps}
		href={item.href}
		class={sidebarLinkVariants({ current, collapsed })}
		aria-current={current ? 'page' : undefined}
	>
		{#if Icon}
			<Icon class={cn('size-4 shrink-0', current && 'text-brand-solid')} aria-hidden="true" />
		{/if}
		<span class={collapsed ? 'sr-only' : 'min-w-0 flex-1 truncate'}>{item.label}</span>
	</a>
	<!-- eslint-enable svelte/no-navigation-without-resolve -->
{/snippet}

{#if collapsed}
	<Tooltip content={item.label} side="right">
		{#snippet children({ props }: { props: TriggerProps })}
			{@render link(props)}
		{/snippet}
	</Tooltip>
{:else}
	{@render link()}
{/if}
