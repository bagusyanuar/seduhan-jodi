<script module lang="ts">
	export type { RadioGroupItem, RadioGroupProps } from './radio-group.types';
</script>

<script lang="ts">
	import { RadioGroup as RadioGroupPrimitive } from 'bits-ui';
	import { cn } from '../../utils/cn';
	import { DISABLED_STATE, FOCUS_RING } from '../../utils/interactive';
	import { getFormFieldContext, joinIds } from '../form-field/form-field.context';
	import type { RadioGroupProps } from './radio-group.types';

	let {
		value = $bindable(''),
		items,
		orientation = 'vertical',
		invalid,
		disabled = false,
		required = false,
		id,
		'aria-labelledby': ariaLabelledBy,
		'aria-describedby': ariaDescribedBy,
		class: className,
		...rest
	}: RadioGroupProps = $props();

	const generatedId = $props.id();
	const field = getFormFieldContext();
	const groupId = $derived(id ?? field?.id ?? generatedId);
	const isInvalid = $derived(invalid ?? field?.invalid ?? false);
	const isRequired = $derived(required || (field?.required ?? false));
	const labelledBy = $derived(ariaLabelledBy ?? field?.labelId);
	const describedBy = $derived(joinIds(ariaDescribedBy, field?.describedBy));
	const resolvedItems = $derived(
		items.map((item, index) => {
			const itemId = `${groupId}-item-${index}`;
			return {
				...item,
				itemId,
				descId: item.description ? `${itemId}-desc` : undefined,
				isDisabled: disabled || Boolean(item.disabled)
			};
		})
	);
</script>

<RadioGroupPrimitive.Root
	{...rest}
	bind:value
	id={groupId}
	{orientation}
	{disabled}
	required={isRequired}
	aria-labelledby={labelledBy}
	aria-describedby={describedBy}
	aria-invalid={isInvalid || undefined}
	class={cn(
		'gap-cozy flex',
		orientation === 'horizontal' ? 'flex-row flex-wrap' : 'flex-col',
		className
	)}
>
	{#each resolvedItems as item (item.value)}
		<div class="gap-cozy flex items-start">
			<RadioGroupPrimitive.Item
				id={item.itemId}
				value={item.value}
				disabled={item.disabled}
				aria-describedby={item.descId}
				class={cn(
					'bg-surface mt-0.5 flex size-4 shrink-0 cursor-pointer items-center justify-center rounded-full border transition-colors',
					isInvalid
						? 'border-danger-line'
						: 'border-line-strong not-disabled:hover:border-ink-subtle',
					'data-[state=checked]:border-brand-solid data-[state=checked]:bg-brand-solid',
					FOCUS_RING,
					DISABLED_STATE
				)}
			>
				{#snippet children({ checked })}
					{#if checked}
						<span class="bg-brand-fg size-1.5 rounded-full" aria-hidden="true"></span>
					{/if}
				{/snippet}
			</RadioGroupPrimitive.Item>
			<div class="flex flex-col">
				<label
					for={item.itemId}
					class={cn(
						'text-ink text-sm leading-5 select-none',
						item.isDisabled ? 'cursor-not-allowed opacity-50' : 'cursor-pointer'
					)}
				>
					{item.label}
				</label>
				{#if item.description}
					<p id={item.descId} class="text-ink-muted text-sm">{item.description}</p>
				{/if}
			</div>
		</div>
	{/each}
</RadioGroupPrimitive.Root>
