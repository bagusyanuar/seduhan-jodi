<script lang="ts">
	import IconPencil from '~icons/lucide/pencil';
	import IconTrash from '~icons/lucide/trash-2';
	import { Button } from '../button';
	import DropdownMenu from './DropdownMenu.svelte';
	import type { DropdownMenuItem } from './dropdown-menu.types';

	/** Harness for the test and the stories; `log` records which item was selected. */
	let {
		onSelect = () => {},
		disableEdit = false,
		open = $bindable(false),
		align = 'end',
		withHeader = false
	}: {
		onSelect?: (label: string) => void;
		disableEdit?: boolean;
		open?: boolean;
		align?: 'start' | 'center' | 'end';
		withHeader?: boolean;
	} = $props();

	let last = $state('');
	const items: DropdownMenuItem[] = $derived([
		{ label: 'Ubah', icon: edit, disabled: disableEdit, onSelect: () => pick('Ubah') },
		{ label: 'Hapus', icon: remove, tone: 'danger', onSelect: () => pick('Hapus') }
	]);

	function pick(label: string): void {
		last = label;
		onSelect(label);
	}
</script>

{#snippet edit()}<IconPencil class="size-4" />{/snippet}
{#snippet remove()}<IconTrash class="size-4" />{/snippet}

{#snippet accountHeader()}<p>Yuli Mock</p>{/snippet}

<DropdownMenu {items} bind:open {align} header={withHeader ? accountHeader : undefined}>
	{#snippet trigger({ props })}
		<Button {...props}>Aksi</Button>
	{/snippet}
</DropdownMenu>
<p data-testid="last">{last}</p>
