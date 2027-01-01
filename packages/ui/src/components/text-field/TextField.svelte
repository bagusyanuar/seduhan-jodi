<script module lang="ts">
	export type { TextFieldProps } from './text-field.types';
</script>

<script lang="ts">
	import { cn } from '../../utils/cn';
	import type { TextFieldProps } from './text-field.types';
	import { FIELD_FOCUS_RING, FIELD_INVALID } from '../../utils/interactive';
	import { getFormFieldContext, joinIds } from '../form-field/form-field.context';

	let {
		value = $bindable(),
		type = 'text',
		id,
		invalid,
		prefix,
		suffix,
		disabled,
		required,
		class: className,
		'aria-describedby': ariaDescribedBy,
		...rest
	}: TextFieldProps = $props();

	const field = getFormFieldContext();
	const isInvalid = $derived(invalid ?? field?.invalid ?? false);
	const isRequired = $derived(Boolean(required) || (field?.required ?? false));
	const describedBy = $derived(joinIds(ariaDescribedBy, field?.describedBy));
</script>

<div
	class={cn(
		'gap-tight bg-surface px-control-x text-ink flex h-9 items-center rounded-md border text-sm transition-colors',
		FIELD_FOCUS_RING,
		isInvalid ? FIELD_INVALID : 'border-line',
		!disabled && !isInvalid && 'hover:border-line-strong',
		disabled && 'cursor-not-allowed opacity-50',
		className
	)}
>
	{#if prefix}
		<span class="text-ink-muted flex shrink-0 items-center">{@render prefix()}</span>
	{/if}
	<input
		bind:value
		{type}
		id={id ?? field?.id}
		{disabled}
		{required}
		aria-required={isRequired || undefined}
		aria-invalid={isInvalid || undefined}
		aria-describedby={describedBy}
		class="placeholder:text-ink-subtle h-full min-w-0 flex-1 bg-transparent outline-none disabled:cursor-not-allowed"
		{...rest}
	/>
	{#if suffix}
		<span class="text-ink-muted flex shrink-0 items-center">{@render suffix()}</span>
	{/if}
</div>
