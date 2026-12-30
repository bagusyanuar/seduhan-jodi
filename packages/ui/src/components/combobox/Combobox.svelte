<script module lang="ts">
	export type { ComboboxProps } from './combobox.types';
</script>

<script lang="ts">
	import { Combobox as ComboboxPrimitive } from 'bits-ui';
	import IconCheck from '~icons/lucide/check';
	import IconChevronDown from '~icons/lucide/chevron-down';
	import { cn } from '../../utils/cn';
	import { FLOATING_ITEM, FLOATING_SURFACE } from '../../utils/floating';
	import { FIELD_FOCUS_RING, INSET_FOCUS_RING } from '../../utils/interactive';
	import { getFormFieldContext, joinIds } from '../form-field/form-field.context';
	import { Spinner } from '../spinner';
	import { filterComboboxItems } from './combobox.filter';
	import type { ComboboxProps } from './combobox.types';

	let {
		value = $bindable(''),
		items,
		inputValue = $bindable(''),
		isLoading = false,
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
	}: ComboboxProps = $props();

	let open = $state(false);
	const field = getFormFieldContext();
	const isInvalid = $derived(invalid ?? field?.invalid ?? false);
	const isRequired = $derived(required || (field?.required ?? false));
	const describedBy = $derived(joinIds(ariaDescribedBy, field?.describedBy));
	const visible = $derived(filterComboboxItems(items, inputValue));
	const selectedLabel = $derived(items.find((item) => item.value === value)?.label ?? '');

	function handleOpenChange(next: boolean): void {
		// A new search starts from the full list each time the list opens.
		if (!next) inputValue = '';
	}

	/** bits-ui opens on a key press only; pasting or autofill opens the list too. */
	function handleInput(event: Event & { currentTarget: HTMLInputElement }): void {
		inputValue = event.currentTarget.value;
		if (!open) open = true;
	}

	function handleValueChange(next: string): void {
		inputValue = '';
		onValueChange?.(next);
	}
</script>

<ComboboxPrimitive.Root
	type="single"
	bind:value
	bind:open
	{items}
	{disabled}
	required={isRequired}
	{name}
	onOpenChange={handleOpenChange}
	onValueChange={handleValueChange}
>
	<div
		class={cn(
			'bg-surface text-ink flex h-9 items-center rounded-md border text-sm transition-colors',
			FIELD_FOCUS_RING,
			isInvalid ? 'border-danger-line' : 'border-line',
			!disabled && !isInvalid && 'hover:border-line-strong',
			disabled && 'cursor-not-allowed opacity-50',
			className
		)}
	>
		<ComboboxPrimitive.Input
			{...rest}
			id={id ?? field?.id}
			defaultValue={selectedLabel}
			{placeholder}
			aria-invalid={isInvalid || undefined}
			aria-required={isRequired || undefined}
			aria-describedby={describedBy}
			oninput={handleInput}
			class="placeholder:text-ink-subtle px-control-x h-full min-w-0 flex-1 bg-transparent outline-none disabled:cursor-not-allowed"
		/>
		<ComboboxPrimitive.Trigger
			aria-label={labels?.toggle ?? 'Tampilkan pilihan'}
			class={cn(
				'text-ink-muted not-disabled:hover:text-ink mr-1 inline-flex size-7 shrink-0 cursor-pointer items-center justify-center rounded-md disabled:cursor-not-allowed',
				INSET_FOCUS_RING
			)}
		>
			<IconChevronDown class="size-4" aria-hidden="true" />
		</ComboboxPrimitive.Trigger>
	</div>
	<ComboboxPrimitive.Portal>
		<ComboboxPrimitive.Content
			sideOffset={4}
			class={cn(
				FLOATING_SURFACE,
				'z-50 max-h-72 w-(--bits-combobox-anchor-width) min-w-40 overflow-y-auto p-1 outline-none'
			)}
		>
			{#if isLoading}
				<div
					class="gap-cozy text-ink-muted flex items-center px-2 py-1.5 text-sm"
					role="presentation"
				>
					<Spinner size="sm" label={labels?.loading ?? 'Memuat'} />
					<span aria-hidden="true">{labels?.loading ?? 'Memuat'}</span>
				</div>
			{:else if visible.length === 0}
				<div class="text-ink-muted px-2 py-1.5 text-sm" role="presentation">
					{labels?.empty ?? 'Tidak ada hasil'}
				</div>
			{:else}
				{#each visible as item (item.value)}
					<ComboboxPrimitive.Item
						value={item.value}
						label={item.label}
						disabled={item.disabled}
						class={FLOATING_ITEM}
					>
						{#snippet children({ selected })}
							<span class="min-w-0 flex-1 truncate">{item.label}</span>
							{#if selected}
								<IconCheck class="text-ink size-4 shrink-0" aria-hidden="true" />
							{/if}
						{/snippet}
					</ComboboxPrimitive.Item>
				{/each}
			{/if}
		</ComboboxPrimitive.Content>
	</ComboboxPrimitive.Portal>
</ComboboxPrimitive.Root>
