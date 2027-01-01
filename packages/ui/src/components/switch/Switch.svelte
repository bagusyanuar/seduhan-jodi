<script module lang="ts">
	export type { SwitchProps } from './switch.types';
</script>

<script lang="ts">
	import { Switch as SwitchPrimitive } from 'bits-ui';
	import { cn } from '../../utils/cn';
	import { DISABLED_STATE, FOCUS_RING } from '../../utils/interactive';
	import { getFormFieldContext, joinIds } from '../form-field/form-field.context';
	import type { SwitchProps } from './switch.types';

	let {
		checked = $bindable(false),
		id,
		disabled = false,
		required = false,
		'aria-describedby': ariaDescribedBy,
		'aria-invalid': ariaInvalid,
		class: className,
		children: label,
		...rest
	}: SwitchProps = $props();

	const generatedId = $props.id();
	const field = getFormFieldContext();
	const controlId = $derived(id ?? field?.id ?? generatedId);
	const describedBy = $derived(joinIds(ariaDescribedBy, field?.describedBy));
	const invalid = $derived(
		ariaInvalid === true || ariaInvalid === 'true' || (field?.invalid ?? false)
	);
</script>

<div class={cn('gap-cozy inline-flex min-h-6 items-center', className)}>
	<SwitchPrimitive.Root
		{...rest}
		bind:checked
		id={controlId}
		{disabled}
		required={required || (field?.required ?? false)}
		aria-describedby={describedBy}
		aria-invalid={invalid || undefined}
		class={cn(
			'peer inline-flex h-5 w-9 shrink-0 cursor-pointer items-center rounded-full border transition-colors',
			'bg-surface-muted border-line-strong data-[state=checked]:border-brand-solid data-[state=checked]:bg-brand-solid',
			FOCUS_RING,
			DISABLED_STATE
		)}
	>
		<SwitchPrimitive.Thumb
			class={cn(
				'pointer-events-none block size-4 rounded-full transition-transform duration-150 motion-reduce:transition-none',
				'bg-ink-muted translate-x-0.5 data-[state=checked]:bg-brand-fg data-[state=checked]:translate-x-4'
			)}
		/>
	</SwitchPrimitive.Root>
	{#if label}
		<label
			for={controlId}
			class={cn(
				'text-ink inline-flex min-h-6 items-center text-sm select-none',
				disabled ? 'cursor-not-allowed opacity-50' : 'cursor-pointer'
			)}
		>
			{@render label()}
		</label>
	{/if}
</div>
