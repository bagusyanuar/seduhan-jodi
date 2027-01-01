<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import ThemeToggle from './ThemeToggle.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/ThemeToggle',
		component: ThemeToggle
	});
</script>

<Story name="Playground" />
