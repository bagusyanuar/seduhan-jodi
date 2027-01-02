<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import ForbiddenState, { type ForbiddenStateProps } from './ForbiddenState.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/ForbiddenState',
		component: ForbiddenState,
		render: template,
		args: { homeHref: '/' },
		argTypes: { homeHref: { control: 'text' } }
	});
</script>

{#snippet template(args: ForbiddenStateProps)}
	<ForbiddenState {...args} />
{/snippet}

<Story name="Playground" />
<Story name="Gelap" globals={{ theme: 'Gelap' }} />
