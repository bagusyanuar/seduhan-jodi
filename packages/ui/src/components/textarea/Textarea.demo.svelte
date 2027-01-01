<script lang="ts">
	import FormField from '../form-field/FormField.svelte';
	import Textarea from './Textarea.svelte';

	let {
		value = $bindable(''),
		withFormField = false,
		required = false,
		hint,
		error,
		maxlength,
		showCount = false,
		disabled = false,
		invalid
	}: {
		value?: string;
		withFormField?: boolean;
		required?: boolean;
		hint?: string;
		error?: string | string[];
		maxlength?: number;
		showCount?: boolean;
		disabled?: boolean;
		invalid?: boolean;
	} = $props();
</script>

{#if withFormField}
	<FormField label="Catatan" for="note-field" {required} {hint} {error}>
		<Textarea bind:value {maxlength} {showCount} {disabled} {invalid} />
	</FormField>
{:else}
	<Textarea aria-label="Catatan" bind:value {maxlength} {showCount} {disabled} {invalid} />
{/if}
<p data-testid="echo">{value}</p>
