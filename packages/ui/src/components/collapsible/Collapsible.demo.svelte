<script lang="ts">
	import { FormField } from '../form-field';
	import { TextField } from '../text-field';
	import Collapsible from './Collapsible.svelte';
	import type { CollapsibleProps } from './collapsible.types';

	let {
		open = $bindable(false),
		title = 'Informasi tambahan',
		description = 'Nomor referensi eksternal dan catatan pengiriman.',
		...props
	}: Partial<CollapsibleProps> = $props();
</script>

<Collapsible bind:open {title} {description} {...props}>
	<div class="gap-loose flex flex-col" data-testid="collapsible-body">
		<FormField label="Referensi Eksternal" for="collapsible-ref">
			<TextField value="EXT-9001" />
		</FormField>
	</div>
</Collapsible>
