<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import AppShellDemo from './AppShell.demo.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/AppShell',
		component: AppShellDemo,
		parameters: { layout: 'fullscreen' },
		args: { currentPath: '/', tall: false },
		argTypes: {
			currentPath: { control: 'text' },
			tall: { control: 'boolean' }
		}
	});
</script>

<Story name="Playground" />
<Story name="Konten panjang" args={{ tall: true }} />
<Story name="Gelap" globals={{ theme: 'Gelap' }} />
