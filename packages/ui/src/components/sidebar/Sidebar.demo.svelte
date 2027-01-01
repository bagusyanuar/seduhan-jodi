<script lang="ts">
	import IconHouse from '~icons/lucide/house';
	import IconSettings from '~icons/lucide/settings';
	import Sidebar from './Sidebar.svelte';
	import type { NavItem } from './sidebar.types';

	/** Harness for the test and the stories. */
	let { currentPath = '/' }: { currentPath?: string } = $props();

	const items: NavItem[] = [
		{ label: 'Dashboard', href: '/', icon: IconHouse },
		{
			label: 'Sistem',
			href: '/settings',
			children: [{ label: 'Pengaturan', href: '/settings', icon: IconSettings }]
		}
	];
</script>

<div class="h-96 w-64">
	<Sidebar {items} {currentPath}>
		{#snippet brand()}<span class="text-lg font-semibold">Yuli</span>{/snippet}
	</Sidebar>
</div>
