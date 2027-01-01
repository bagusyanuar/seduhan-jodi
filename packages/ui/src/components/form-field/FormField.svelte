<script module lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';

	export type FormFieldProps = Omit<HTMLAttributes<HTMLDivElement>, 'children'> & {
		label: string;
		/** Id of the control; hint and error ids are derived from it. */
		for: string;
		required?: boolean;
		hint?: string;
		error?: string | string[];
		children?: Snippet;
	};
</script>

<script lang="ts">
	import { cn } from '../../utils/cn';
	import HelperText from '../helper-text/HelperText.svelte';
	import Label from '../label/Label.svelte';
	import { setFormFieldContext } from './form-field.context';

	let {
		label,
		for: htmlFor,
		required = false,
		hint,
		error,
		class: className,
		children,
		...rest
	}: FormFieldProps = $props();

	const errors = $derived(
		(error === undefined ? [] : Array.isArray(error) ? error : [error]).filter(
			(message) => message !== ''
		)
	);
	const labelId = $derived(`${htmlFor}-label`);
	const hintId = $derived(`${htmlFor}-hint`);
	const errorId = $derived(`${htmlFor}-error`);
	const describedBy = $derived(
		[hint ? hintId : undefined, errors.length > 0 ? errorId : undefined]
			.filter(Boolean)
			.join(' ') || undefined
	);

	setFormFieldContext({
		get id() {
			return htmlFor;
		},
		get labelId() {
			return labelId;
		},
		get describedBy() {
			return describedBy;
		},
		get invalid() {
			return errors.length > 0;
		},
		get required() {
			return required;
		}
	});
</script>

<div class={cn('gap-tight flex flex-col', className)} {...rest}>
	<Label for={htmlFor} id={labelId} {required}>{label}</Label>
	{@render children?.()}
	{#if hint}
		<HelperText id={hintId}>{hint}</HelperText>
	{/if}
	<HelperText id={errorId} tone="danger" messages={error} />
</div>
