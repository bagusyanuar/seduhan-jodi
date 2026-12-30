<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import DataTableDemo from './DataTable.demo.svelte';

	// The table instance is built inside the demo harness: createDataTable creates effects, which
	// would orphan in this file's script (tanstack-svelte skill section 3).
	const { Story } = defineMeta({
		title: 'Komponen/DataTable',
		component: DataTableDemo,
		args: {
			totalRows: 23,
			pageSize: 10,
			manual: false,
			isFetching: false,
			stickyHeader: true,
			emptyLabel: 'Tidak ada data'
		},
		argTypes: {
			totalRows: { control: { type: 'number', min: 0, max: 500 } },
			pageSize: { control: 'select', options: [10, 20, 50, 100] },
			manual: { control: 'boolean' },
			isFetching: { control: 'boolean' },
			stickyHeader: { control: 'boolean' },
			emptyLabel: { control: 'text' },
			frozenPagination: { table: { disable: true } }
		}
	});
</script>

<Story name="Playground" />
<Story name="Berisi data" args={{ totalRows: 8 }} />
<Story name="Kosong" args={{ totalRows: 0 }} />
<Story name="Memuat ulang" args={{ isFetching: true }} />
<Story name="Banyak halaman" args={{ totalRows: 230 }} />
<Story name="Paginasi server" args={{ totalRows: 230, manual: true }} />
<Story name="Gelap" args={{ totalRows: 45 }} globals={{ theme: 'Gelap' }} />
