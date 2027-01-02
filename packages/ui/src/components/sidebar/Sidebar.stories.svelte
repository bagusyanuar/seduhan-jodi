<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import SidebarDemo from './Sidebar.demo.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/Sidebar',
		component: SidebarDemo,
		args: { currentPath: '/', collapsed: false },
		argTypes: {
			currentPath: { control: 'text' },
			collapsed: { control: 'boolean' }
		}
	});
</script>

<Story name="Playground" />
<Story name="Mode rail" args={{ collapsed: true }} />
<Story name="Halaman turunan aktif" args={{ currentPath: '/settings/users' }} />
<Story name="Gelap" globals={{ theme: 'Gelap' }} />
