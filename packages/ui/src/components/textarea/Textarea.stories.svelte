<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import Textarea from './Textarea.svelte';
	import type { TextareaProps } from './textarea.types';

	const { Story } = defineMeta({
		title: 'Komponen/Textarea',
		component: Textarea,
		render: template,
		args: {
			placeholder: 'Alasan penyesuaian stok',
			value: '',
			rows: 3,
			invalid: false,
			disabled: false,
			readonly: false,
			showCount: false
		},
		argTypes: {
			rows: { control: 'number' },
			maxlength: { control: 'number' },
			showCount: { control: 'boolean' },
			invalid: { control: 'boolean' },
			disabled: { control: 'boolean' },
			readonly: { control: 'boolean' },
			placeholder: { control: 'text' },
			value: { control: 'text' }
		}
	});
</script>

{#snippet template(args: TextareaProps)}
	<Textarea aria-label="Alasan penyesuaian" class="w-80" {...args} />
{/snippet}

<Story name="Playground" />
<Story name="Invalid" args={{ invalid: true }} />
<Story name="Disabled" args={{ disabled: true, value: 'Stok rusak saat pengiriman' }} />
<Story name="Readonly" args={{ readonly: true, value: 'Catatan gudang pusat' }} />
<Story
	name="Dengan penghitung"
	args={{ maxlength: 200, showCount: true, value: 'Selisih hitung' }}
/>
<Story name="Gelap" args={{ invalid: true }} globals={{ theme: 'Gelap' }} />
