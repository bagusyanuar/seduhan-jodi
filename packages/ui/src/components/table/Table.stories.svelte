<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import TableDemo from './Table.demo.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/Table',
		component: TableDemo,
		args: { stickyHeader: false },
		argTypes: { stickyHeader: { control: 'boolean' } }
	});
</script>

<Story name="Playground" />
<Story name="Header sticky" args={{ stickyHeader: true }} />
<Story name="Gelap" globals={{ theme: 'Gelap' }} />
