<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import AppShellDemo from './AppShell.demo.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/AppShell',
		component: AppShellDemo,
		parameters: { layout: 'fullscreen' },
		args: { currentPath: '/' },
		argTypes: { currentPath: { control: 'text' } }
	});
</script>

<Story name="Playground" />
<Story name="Gelap" globals={{ theme: 'Gelap' }} />
