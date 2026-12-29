<script module lang="ts">
	import type { Snippet } from 'svelte';
	import type { ClassValue } from 'svelte/elements';

	export type CheckboxProps = {
		checked?: boolean;
		indeterminate?: boolean;
		id?: string;
		name?: string;
		value?: string;
		disabled?: boolean;
		required?: boolean;
		onCheckedChange?: (checked: boolean) => void;
		'aria-describedby'?: string;
		class?: ClassValue;
		/** The label, rendered next to the box and linked to it. */
		children?: Snippet;
	};
</script>

<script lang="ts">
	import { Checkbox as CheckboxPrimitive } from 'bits-ui';
	import IconCheck from '~icons/lucide/check';
	import IconMinus from '~icons/lucide/minus';
	import { cn } from '../../utils/cn';
	import { DISABLED_STATE, FOCUS_RING } from '../../utils/interactive';
	import { getFormFieldContext, joinIds } from '../form-field/form-field.context';

	let {
		checked = $bindable(false),
		indeterminate = $bindable(false),
		id,
		name,
		value,
		disabled = false,
		required = false,
		onCheckedChange,
		'aria-describedby': ariaDescribedBy,
		class: className,
		children: label
	}: CheckboxProps = $props();

	const generatedId = $props.id();
	const field = getFormFieldContext();
	const controlId = $derived(id ?? field?.id ?? generatedId);
	const describedBy = $derived(joinIds(ariaDescribedBy, field?.describedBy));
</script>

<div class={cn('gap-cozy inline-flex items-center', className)}>
	<CheckboxPrimitive.Root
		bind:checked
		bind:indeterminate
		id={controlId}
		{name}
		{value}
		{disabled}
		required={required || (field?.required ?? false)}
		{onCheckedChange}
		aria-describedby={describedBy}
		aria-invalid={field?.invalid || undefined}
		class={cn(
			'border-line-strong bg-surface text-brand-fg hover:border-ink-subtle flex size-4 shrink-0 cursor-pointer items-center justify-center rounded-md border transition-colors',
			'data-[state=checked]:border-brand-solid data-[state=checked]:bg-brand-solid data-[state=indeterminate]:border-brand-solid data-[state=indeterminate]:bg-brand-solid',
			FOCUS_RING,
			DISABLED_STATE
		)}
	>
		{#snippet children({ checked: isChecked, indeterminate: isIndeterminate })}
			{#if isIndeterminate}
				<IconMinus class="size-3.5" aria-hidden="true" />
			{:else if isChecked}
				<IconCheck class="size-3.5" aria-hidden="true" />
			{/if}
		{/snippet}
	</CheckboxPrimitive.Root>
	{#if label}
		<label
			for={controlId}
			class={cn(
				'text-ink text-sm select-none',
				disabled ? 'cursor-not-allowed opacity-50' : 'cursor-pointer'
			)}
		>
			{@render label()}
		</label>
	{/if}
</div>
