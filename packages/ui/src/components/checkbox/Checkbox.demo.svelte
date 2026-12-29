<script lang="ts">
	import Checkbox, { type CheckboxProps } from './Checkbox.svelte';

	let { checked = $bindable(false), ...props }: CheckboxProps = $props();
</script>

<Checkbox bind:checked {...props}>Aktif</Checkbox>
<p data-testid="echo">{checked ? 'ya' : 'tidak'}</p>
