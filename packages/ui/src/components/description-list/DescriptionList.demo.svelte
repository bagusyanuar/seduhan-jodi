<script lang="ts">
	import { Badge } from '../badge';
	import DescriptionList from './DescriptionList.svelte';
	import type { DescriptionListItem, DescriptionListProps } from './description-list.types';

	let {
		columns = 2,
		labels,
		items,
		...props
	}: Partial<DescriptionListProps> = $props();

	const defaultItems: DescriptionListItem[] = $derived([
		{ label: 'Nomor PO', value: 'PO-2026-0142' },
		{ label: 'Status', content: statusBadge, value: 'ignored-when-content-present' },
		{ label: 'Total', value: 'Rp 12.500.000', numeric: true },
		{ label: 'Referensi Eksternal', value: null },
		{ label: 'Gudang Tujuan', value: '' },
		{
			label: 'Catatan Pengiriman',
			value:
				'Pengiriman dilakukan bertahap setiap hari Selasa dan Jumat pagi dengan konfirmasi penerima di gerbang utama tanpa melewati jam operasional.',
			span: 2
		}
	]);
</script>

{#snippet statusBadge()}
	<Badge tone="success">Disetujui</Badge>
{/snippet}

<DescriptionList items={items ?? defaultItems} {columns} {labels} {...props} />
