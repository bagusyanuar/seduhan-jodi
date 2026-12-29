<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import Spinner from './Spinner.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/Spinner',
		component: Spinner,
		args: { size: 'md', label: 'Memuat' },
		argTypes: { size: { control: 'select', options: ['sm', 'md'] }, label: { control: 'text' } }
	});
</script>

<Story name="Playground" />
<Story name="Small" args={{ size: 'sm' }} />
<Story name="Gelap" globals={{ theme: 'Gelap' }} />
