<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import TextField from './TextField.svelte';
	import type { TextFieldProps } from './text-field.types';

	const { Story } = defineMeta({
		title: 'Komponen/TextField',
		component: TextField,
		render: template,
		args: {
			placeholder: 'Nama barang',
			value: '',
			id: 'item-name',
			name: 'name',
			invalid: false,
			disabled: false,
			readonly: false
		},
		argTypes: {
			type: { control: 'select', options: ['text', 'email', 'number', 'search', 'tel', 'url'] },
			invalid: { control: 'boolean' },
			disabled: { control: 'boolean' },
			readonly: { control: 'boolean' },
			placeholder: { control: 'text' },
			value: { control: 'text' },
			id: { control: 'text' },
			name: { control: 'text' }
		}
	});
</script>

{#snippet template(args: TextFieldProps)}
	<TextField aria-label="Nama barang" class="w-72" {...args} />
{/snippet}

<Story name="Playground" />
<Story name="Invalid" args={{ invalid: true }} />
<Story name="Disabled" args={{ disabled: true, value: 'Kopi Arabika' }} />
<Story name="Prefix dan suffix">
	{#snippet template(args: TextFieldProps)}
		<TextField aria-label="Harga" class="w-72" {...args}>
			{#snippet prefix()}Rp{/snippet}
			{#snippet suffix()}/pcs{/snippet}
		</TextField>
	{/snippet}
</Story>
<Story name="Gelap" args={{ invalid: true }} globals={{ theme: 'Gelap' }} />
