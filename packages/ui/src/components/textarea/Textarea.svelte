<script module lang="ts">
	export type { TextareaProps } from './textarea.types';
</script>

<script lang="ts">
	import { cn } from '../../utils/cn';
	import {
		CONTROL_FIELD_FOCUS_RING,
		CONTROL_FIELD_INVALID,
		DISABLED_STATE
	} from '../../utils/interactive';
	import { getFormFieldContext, joinIds } from '../form-field/form-field.context';
	import type { TextareaProps } from './textarea.types';

	let {
		value = $bindable(''),
		rows = 3,
		maxlength,
		showCount = false,
		invalid,
		id,
		disabled,
		required,
		class: className,
		'aria-describedby': ariaDescribedBy,
		...rest
	}: TextareaProps = $props();

	const field = getFormFieldContext();
	const isInvalid = $derived(invalid ?? field?.invalid ?? false);
	const isRequired = $derived(Boolean(required) || (field?.required ?? false));
	const describedBy = $derived(joinIds(ariaDescribedBy, field?.describedBy));
	const hasCounter = $derived(showCount && maxlength !== undefined);
	const currentLength = $derived((value ?? '').length);

	const textareaClasses = $derived(
		cn(
			'bg-surface px-control-x py-control-y text-ink placeholder:text-ink-subtle w-full resize-y rounded-md border text-sm transition-colors',
			CONTROL_FIELD_FOCUS_RING,
			isInvalid ? CONTROL_FIELD_INVALID : 'border-line',
			!disabled && !isInvalid && 'hover:border-line-strong',
			DISABLED_STATE,
			!hasCounter && className
		)
	);
</script>

{#snippet control()}
	<textarea
		bind:value
		{rows}
		{maxlength}
		id={id ?? field?.id}
		{disabled}
		{required}
		aria-required={isRequired || undefined}
		aria-invalid={isInvalid || undefined}
		aria-describedby={describedBy}
		class={textareaClasses}
		{...rest}></textarea>
{/snippet}

{#if hasCounter}
	<div class={cn('gap-tight flex flex-col', className)}>
		{@render control()}
		<p class="text-ink-muted text-right text-sm tabular-nums" aria-hidden="true">
			{currentLength}/{maxlength}
		</p>
	</div>
{:else}
	{@render control()}
{/if}
