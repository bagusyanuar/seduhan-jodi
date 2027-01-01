<script lang="ts">
	import IconHouse from '~icons/lucide/house';
	import { Header } from '../header';
	import { Sidebar, type NavItem } from '../sidebar';
	import AppShell from './AppShell.svelte';

	/** Harness for the test and the stories. */
	let { currentPath = '/' }: { currentPath?: string } = $props();

	const items: NavItem[] = [{ label: 'Dashboard', href: '/', icon: IconHouse }];
</script>

<AppShell>
	{#snippet sidebar()}
		<Sidebar {items} {currentPath}>
			{#snippet brand()}<span class="text-lg font-semibold">Yuli</span>{/snippet}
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
</AppShell>
