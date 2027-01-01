<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import SidebarDemo from './Sidebar.demo.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/Sidebar',
		component: SidebarDemo,
		args: { currentPath: '/' },
		argTypes: { currentPath: { control: 'text' } }
	});
</script>

<Story name="Playground" />
<Story name="Halaman turunan aktif" args={{ currentPath: '/settings/users' }} />
<Story name="Gelap" globals={{ theme: 'Gelap' }} />
