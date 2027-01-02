<script lang="ts">
	import { cn } from '../../utils/cn';
	import { isCurrentPath } from './sidebar.paths';
	import type { NavItem } from './sidebar.types';
	import { sidebarLinkVariants } from './sidebar.variants';

	let { item, currentPath }: { item: NavItem; currentPath: string } = $props();

	const current = $derived(isCurrentPath(item.href, currentPath));
	const Icon = $derived(item.icon);
</script>

<!-- The app owns the URL: it is an internal route of the SPA. -->
<!-- eslint-disable svelte/no-navigation-without-resolve -->
<a
	href={item.href}
	class={sidebarLinkVariants({ current })}
	aria-current={current ? 'page' : undefined}
>
	{#if Icon}
		<Icon class={cn('size-4 shrink-0', current && 'text-brand-solid')} aria-hidden="true" />
	{/if}
	<span class="min-w-0 flex-1 truncate">{item.label}</span>
</a>
<!-- eslint-enable svelte/no-navigation-without-resolve -->
