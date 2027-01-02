<script lang="ts">
	import IconHouse from '~icons/lucide/house';
	import { Header } from '../header';
	import { Sidebar, type NavItem } from '../sidebar';
	import AppShell from './AppShell.svelte';

	/** Harness for the test and the stories. */
	let {
		currentPath = '/',
		scrollKey = '/',
		tall = false
	}: { currentPath?: string; scrollKey?: string; tall?: boolean } = $props();

	const items: NavItem[] = [{ label: 'Dashboard', href: '/', icon: IconHouse }];
</script>

<AppShell {scrollKey}>
	{#snippet sidebar({ collapsed })}
		<Sidebar {items} {currentPath} {collapsed}>
			{#snippet brand()}<span class="text-lg font-semibold">
					{collapsed ? 'Y' : 'Yuli'}
				</span>{/snippet}
		</Sidebar>
	{/snippet}
	{#snippet header()}
		<Header
			title="Dashboard"
			user={{ name: 'Yuli Mock', companyName: 'PT Yuli Distribusi' }}
			onLogout={() => {}}
		/>
	{/snippet}
	<p>Isi halaman</p>
	{#if tall}
		<div class="h-[2000px]" data-testid="tall-spacer"></div>
	{/if}
</AppShell>
