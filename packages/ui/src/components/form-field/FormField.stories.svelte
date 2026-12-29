<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import TextField from '../text-field/TextField.svelte';
	import FormField, { type FormFieldProps } from './FormField.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/FormField',
		component: FormField,
		render: template,
		args: {
			label: 'Nama barang',
			for: 'item-name',
			required: false,
			hint: 'Maksimal 100 karakter'
		},
		argTypes: {
			label: { control: 'text' },
			required: { control: 'boolean' },
			hint: { control: 'text' },
			error: { control: 'text' }
		}
	});
</script>

{#snippet template(args: FormFieldProps)}
	<FormField class="w-80" {...args}>
		<TextField placeholder="Kopi Arabika" />
	</FormField>
{/snippet}

<Story name="Playground" />
<Story name="Required" args={{ required: true }} />
<Story name="Error" args={{ required: true, error: 'Nama barang wajib diisi' }} />
<Story name="Beberapa error" args={{ error: ['Kode wajib diisi', 'Kode sudah dipakai'] }} />
<Story name="Gelap" args={{ error: 'Nama barang wajib diisi' }} globals={{ theme: 'Gelap' }} />
