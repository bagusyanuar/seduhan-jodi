<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import SearchField from './SearchField.svelte';
	import type { SearchFieldProps } from './search-field.types';

	const { Story } = defineMeta({
		title: 'Komponen/SearchField',
		component: SearchField,
		render: template,
		args: {
			value: '',
			placeholder: 'Cari barang',
			disabled: false
		},
		argTypes: {
			value: { control: 'text' },
			placeholder: { control: 'text' },
			disabled: { control: 'boolean' },
			debounceMs: { control: 'number' }
		}
	});
</script>

{#snippet template(args: SearchFieldProps)}
	<SearchField class="w-72" {...args} />
{/snippet}

<Story name="Playground" />
<Story name="Terisi" args={{ value: 'Kopi Arabika' }} />
<Story name="Disabled" args={{ disabled: true, value: 'Gula aren' }} />
<Story name="Gelap" args={{ value: 'Susu UHT' }} globals={{ theme: 'Gelap' }} />
