<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import TokensDemo from './Tokens.demo.svelte';

	const { Story } = defineMeta({
		title: 'Foundations/Tokens',
		component: TokensDemo,
		parameters: { layout: 'fullscreen' }
	});
</script>

<Story name="Terang" globals={{ theme: 'Terang' }} />

<Story name="Gelap" globals={{ theme: 'Gelap' }} />
