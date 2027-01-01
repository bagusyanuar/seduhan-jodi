<script module lang="ts">
	export type { SelectItem, SelectProps } from './select.types';
</script>

<script lang="ts">
	import { Select as SelectPrimitive } from 'bits-ui';
	import IconCheck from '~icons/lucide/check';
	import IconChevronDown from '~icons/lucide/chevron-down';
	import { cn } from '../../utils/cn';
	import { FLOATING_ITEM, FLOATING_SURFACE } from '../../utils/floating';
	import { CONTROL_FIELD_FOCUS_RING, CONTROL_FIELD_INVALID } from '../../utils/interactive';
	import { getFormFieldContext, joinIds } from '../form-field/form-field.context';
	import type { SelectProps } from './select.types';

	let {
		value = $bindable(''),
		items,
		placeholder,
		invalid,
		disabled = false,
		required = false,
		id,
		name,
		onValueChange,
		labels,
		class: className,
		'aria-describedby': ariaDescribedBy,
		...rest
	}: SelectProps = $props();

	const field = getFormFieldContext();
	const isInvalid = $derived(invalid ?? field?.invalid ?? false);
	const isRequired = $derived(required || (field?.required ?? false));
	const describedBy = $derived(joinIds(ariaDescribedBy, field?.describedBy));
	const selected = $derived(items.find((item) => item.value === value));
	const placeholderText = $derived(placeholder ?? labels?.placeholder ?? 'Pilih');
</script>

<SelectPrimitive.Root
	type="single"
	bind:value
	{items}
	{disabled}
	required={isRequired}
	{name}
	{onValueChange}
>
	<SelectPrimitive.Trigger
		{...rest}
		id={id ?? field?.id}
		aria-invalid={isInvalid || undefined}
		aria-required={isRequired || undefined}
		aria-describedby={describedBy}
		class={cn(
			'gap-tight bg-surface px-control-x text-ink flex h-9 w-full cursor-pointer items-center justify-between rounded-md border text-left text-sm transition-colors',
			CONTROL_FIELD_FOCUS_RING,
			isInvalid
				? CONTROL_FIELD_INVALID
				: 'border-line not-disabled:not-focus-visible:hover:border-line-strong',
			'disabled:cursor-not-allowed disabled:opacity-50',
			className
		)}
	>
		<span class={cn('truncate', !selected && 'text-ink-subtle')}>
			{selected?.label ?? placeholderText}
		</span>
		<IconChevronDown class="text-ink-muted size-4 shrink-0" aria-hidden="true" />
	</SelectPrimitive.Trigger>
	<SelectPrimitive.Portal>
		<SelectPrimitive.Content
			sideOffset={4}
			class={cn(
				FLOATING_SURFACE,
				'z-50 max-h-72 w-(--bits-select-anchor-width) min-w-40 overflow-y-auto p-1 outline-none'
			)}
		>
			<SelectPrimitive.Viewport>
				{#each items as item (item.value)}
					<SelectPrimitive.Item
						value={item.value}
						label={item.label}
						disabled={item.disabled}
						class={FLOATING_ITEM}
					>
						{#snippet children({ selected: isSelected })}
							<span class="min-w-0 flex-1 truncate">{item.label}</span>
							{#if isSelected}
								<IconCheck class="text-ink size-4 shrink-0" aria-hidden="true" />
							{/if}
						{/snippet}
					</SelectPrimitive.Item>
				{/each}
			</SelectPrimitive.Viewport>
		</SelectPrimitive.Content>
	</SelectPrimitive.Portal>
</SelectPrimitive.Root>
