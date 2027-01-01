<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import Label from './Label.svelte';
	import type { LabelProps } from './label.types';

	const { Story } = defineMeta({
		title: 'Komponen/Label',
		component: Label,
		render: template,
		args: {
			for: 'nama-barang',
			required: false,
			as: 'label'
		},
		argTypes: {
			as: { control: 'select', options: ['label', 'legend', 'span'] },
			required: { control: 'boolean' },
			for: { control: 'text' },
			id: { control: 'text' }
		}
	});
</script>

{#snippet template(args: LabelProps)}
	<Label {...args}>Nama barang</Label>
{/snippet}

<Story name="Playground" />
<Story name="Wajib diisi" args={{ required: true }} />
<Story name="Sebagai legend">
	{#snippet template()}
		<fieldset class="border-line gap-tight flex flex-col rounded-md border p-3">
			<Label as="legend" required>Izin akses</Label>
			<p class="text-ink-muted text-sm">Pilih minimal satu izin.</p>
		</fieldset>
	{/snippet}
</Story>
<Story name="Sebagai span" args={{ as: 'span', id: 'label-rentang', for: undefined }} />
<Story name="Gelap" args={{ required: true }} globals={{ theme: 'Gelap' }} />
