<script lang="ts">
	import Checkbox from '../checkbox/Checkbox.svelte';
	import TextField from '../text-field/TextField.svelte';
	import FormField, { type FormFieldProps } from './FormField.svelte';

	let {
		control = 'text',
		...props
	}: Omit<FormFieldProps, 'children'> & { control?: 'text' | 'checkbox' } = $props();
</script>

<FormField {...props}>
	{#if control === 'checkbox'}
		<Checkbox>Setuju</Checkbox>
	{:else}
		<TextField />
	{/if}
</FormField>
