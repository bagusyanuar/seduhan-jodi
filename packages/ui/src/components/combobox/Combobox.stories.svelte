<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import { fn } from 'storybook/test';
	import ComboboxDemo from './Combobox.demo.svelte';
	import type { ComboboxProps } from './combobox.types';

	const { Story } = defineMeta({
		title: 'Komponen/Combobox',
		component: ComboboxDemo,
		render: template,
		args: {
			value: '',
			inputValue: '',
			isLoading: false,
			serverSearch: false,
			hasMore: false,
			isLoadingMore: false,
			errorMessage: undefined,
			placeholder: 'Cari supplier',
			invalid: false,
			disabled: false,
			required: false,
			clearable: false,
			name: 'supplier',
			labels: {
				empty: 'Tidak ada hasil',
				loading: 'Memuat',
				loadingMore: 'Memuat lagi',
				retry: 'Coba lagi'
			},
			onValueChange: fn(),
			onLoadMore: fn(),
			onRetry: fn(),
			onOpenChange: fn()
		},
		argTypes: {
			value: { control: 'select', options: ['', 'sup-1', 'sup-2', 'sup-3'] },
			inputValue: { control: 'text' },
			isLoading: { control: 'boolean' },
			serverSearch: { control: 'boolean' },
			hasMore: { control: 'boolean' },
			isLoadingMore: { control: 'boolean' },
			errorMessage: { control: 'text' },
			placeholder: { control: 'text' },
			invalid: { control: 'boolean' },
			disabled: { control: 'boolean' },
			required: { control: 'boolean' },
			clearable: { control: 'boolean' },
			name: { control: 'text' },
			labels: { control: 'object' }
		}
	});
</script>

{#snippet template(args: Partial<ComboboxProps>)}
	<div class="w-72"><ComboboxDemo {...args} /></div>
{/snippet}

<Story name="Playground" />
<Story name="Terpilih" args={{ value: 'sup-2' }} />
<Story name="Bisa dihapus" args={{ value: 'sup-2', clearable: true }} />
<Story name="Loading" args={{ isLoading: true }} />
<Story name="Memuat lagi" args={{ hasMore: true, isLoadingMore: true }} />
<Story name="Error" args={{ items: [], errorMessage: 'Gagal memuat data' }} />
<Story name="Error dengan daftar" args={{ errorMessage: 'Gagal memuat halaman berikutnya' }} />
<Story name="Daftar kosong" args={{ items: [] }} />
<Story name="Disabled" args={{ value: 'sup-1', disabled: true }} />
<Story name="Invalid" args={{ invalid: true }} />
<Story name="Gelap" args={{ value: 'sup-2' }} globals={{ theme: 'Gelap' }} />
