<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import RouteError, { type RouteErrorProps } from './RouteError.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/RouteError',
		component: RouteError,
		render: template,
		args: { status: 404, homeHref: '/' },
		argTypes: {
			status: { control: 'number' },
			homeHref: { control: 'text' }
		}
	});
</script>

{#snippet template(args: RouteErrorProps)}
	<RouteError {...args} />
{/snippet}

<Story name="Not found" />
<Story name="Server error" args={{ status: 500 }} />
<Story name="Gelap" globals={{ theme: 'Gelap' }} />
