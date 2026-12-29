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
	<label for={htmlFor} class="text-ink text-sm font-medium">
		{label}
		{#if required}
			<span class="text-danger-text" aria-hidden="true">*</span>
		{/if}
	</label>
	{@render children?.()}
	{#if hint}
		<p id={hintId} class="text-ink-muted text-sm">{hint}</p>
	{/if}
	{#if errors.length > 0}
		<div id={errorId} role="alert" class="text-danger-text flex flex-col text-sm">
			{#each errors as message, index (index)}
				<p>{message}</p>
			{/each}
		</div>
	{/if}
</div>
