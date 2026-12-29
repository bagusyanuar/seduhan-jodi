<script lang="ts">
	import Checkbox from './Checkbox.svelte';
	import type { CheckboxProps } from './checkbox.types';

	let { checked = $bindable(false), ...props }: CheckboxProps = $props();
</script>

<Checkbox bind:checked {...props}>Aktif</Checkbox>
<p data-testid="echo">{checked ? 'ya' : 'tidak'}</p>
