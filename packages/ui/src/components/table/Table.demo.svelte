<script lang="ts">
	import Table from './Table.svelte';
	import TableBody from './TableBody.svelte';
	import TableCell from './TableCell.svelte';
	import TableHead from './TableHead.svelte';
	import TableHeader from './TableHeader.svelte';
	import TableRow from './TableRow.svelte';

	/** Harness for the test and the stories: a static table with no sorting or paging. */
	let { stickyHeader = false }: { stickyHeader?: boolean } = $props();

	const rows = [
		{ code: 'BRG-001', name: 'Gula pasir', unit: 'kg', stock: 1250 },
		{ code: 'BRG-002', name: 'Kopi arabika', unit: 'kg', stock: 84 },
		{ code: 'BRG-003', name: 'Cup 12 oz', unit: 'pcs', stock: 12000 }
	];
</script>

<Table aria-label="Stok gudang">
	<TableHeader sticky={stickyHeader}>
		<TableRow>
			<TableHead>Kode</TableHead>
			<TableHead>Nama</TableHead>
			<TableHead>Satuan</TableHead>
			<TableHead numeric>Stok</TableHead>
		</TableRow>
	</TableHeader>
	<TableBody>
		{#each rows as row (row.code)}
			<TableRow>
				<TableCell>{row.code}</TableCell>
				<TableCell>{row.name}</TableCell>
				<TableCell>{row.unit}</TableCell>
				<TableCell numeric>{row.stock.toLocaleString('id-ID')}</TableCell>
			</TableRow>
		{/each}
	</TableBody>
</Table>
