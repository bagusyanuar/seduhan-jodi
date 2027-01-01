<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import DataTableViewDemo from './DataTableView.demo.svelte';

	// The table instance is built inside the demo harness: createDataTable creates effects, which
	// would orphan in this file's script (tanstack-svelte skill section 3).
	const { Story } = defineMeta({
		title: 'Komponen/DataTableView',
		component: DataTableViewDemo,
		args: {
			totalRows: 23,
			isLoading: false,
			isFetching: false
		},
		argTypes: {
			totalRows: { control: { type: 'number', min: 0, max: 500 } },
			isLoading: { control: 'boolean' },
			isEmpty: { control: 'boolean' },
			isFetching: { control: 'boolean' },
			errorMessage: { control: 'text' },
			emptyTitle: { control: 'text' },
			emptyDescription: { control: 'text' }
		}
	});
</script>

<Story name="Playground" />
<Story name="Memuat" args={{ isLoading: true }} />
<Story name="Kosong" args={{ totalRows: 0, isEmpty: true }} />
<Story name="Gagal" args={{ errorMessage: 'Koneksi ke server terputus.', onRetry: () => {} }} />
<Story name="Memuat ulang" args={{ isFetching: true }} />
<Story name="Gelap" globals={{ theme: 'Gelap' }} />
