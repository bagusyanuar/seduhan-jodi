<script lang="ts">
	import { Button } from '../button';
	import { FormField } from '../form-field';
	import { TextField } from '../text-field';
	import Sheet from './Sheet.svelte';
	import type { SheetProps } from './sheet.types';

	let {
		open = $bindable(false),
		title = 'Filter Pesanan',
		...props
	}: Partial<SheetProps> = $props();
</script>

<Button onclick={() => (open = true)}>Buka panel</Button>
<Sheet bind:open {title} {...props}>
	<div class="gap-loose flex flex-col">
		<FormField label="Pemasok" for="sheet-supplier">
			<TextField value="PT Kopi Nusantara" />
		</FormField>
		<FormField label="Gudang" for="sheet-warehouse">
			<TextField value="Gudang Utama" />
		</FormField>
	</div>
	{#snippet footer()}
		<Button onclick={() => (open = false)}>Reset</Button>
		<Button variant="primary" onclick={() => (open = false)}>Terapkan</Button>
	{/snippet}
</Sheet>
<p data-testid="state">{open ? 'terbuka' : 'tertutup'}</p>
