<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import HelperText from './HelperText.svelte';
	import type { HelperTextProps } from './helper-text.types';

	const { Story } = defineMeta({
		title: 'Komponen/HelperText',
		component: HelperText,
		render: template,
		args: {
			id: 'helper-demo',
			tone: 'muted',
			live: true
		},
		argTypes: {
			tone: { control: 'select', options: ['muted', 'danger'] },
			live: { control: 'boolean' },
			id: { control: 'text' }
		}
	});
</script>

{#snippet template(args: HelperTextProps)}
	{#if args.tone === 'danger'}
		<HelperText {...args} />
	{:else}
		<HelperText {...args}>Gunakan huruf kapital tanpa spasi.</HelperText>
	{/if}
{/snippet}

<Story name="Playground" />
<Story name="Error tunggal" args={{ tone: 'danger', messages: 'Kode barang wajib diisi' }} />
<Story
	name="Error banyak"
	args={{ tone: 'danger', messages: ['Minimal 3 karakter', 'Hanya huruf dan angka'] }}
/>
<Story
	name="Tanpa live alert"
	args={{ tone: 'danger', live: false, messages: 'Jumlah harus lebih dari 0' }}
/>
<Story
	name="Gelap"
	args={{ tone: 'danger', messages: 'Wajib diisi' }}
	globals={{ theme: 'Gelap' }}
/>
