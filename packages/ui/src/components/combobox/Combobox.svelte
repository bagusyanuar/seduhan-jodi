<script module lang="ts">
	export type { ComboboxProps } from './combobox.types';
</script>

<script lang="ts">
	import { Combobox as ComboboxPrimitive } from 'bits-ui';
	import IconCheck from '~icons/lucide/check';
	import IconChevronDown from '~icons/lucide/chevron-down';
	import IconX from '~icons/lucide/x';
	import { cn } from '../../utils/cn';
	import { FLOATING_ITEM, FLOATING_SURFACE } from '../../utils/floating';
	import { FIELD_FOCUS_RING, FIELD_INVALID, INSET_FOCUS_RING } from '../../utils/interactive';
	import { getFormFieldContext, joinIds } from '../form-field/form-field.context';
	import IconLoader from '~icons/lucide/loader-circle';
	import { filterComboboxItems } from './combobox.filter';
	import type { ComboboxProps } from './combobox.types';

	let {
		value = $bindable(''),
		items,
		inputValue = $bindable(''),
		isLoading = false,
		serverSearch = false,
		hasMore = false,
		isLoadingMore = false,
		onLoadMore,
		errorMessage,
		onRetry,
		onOpenChange,
		placeholder,
		invalid,
		disabled = false,
		required = false,
		clearable = false,
		id,
		name,
		onValueChange,
		labels,
		class: className,
		'aria-describedby': ariaDescribedBy,
		...rest
	}: ComboboxProps = $props();

	let open = $state(false);
	/** The list takes its width and position from the field; bits-ui would use the input alone. */
	let anchor = $state<HTMLDivElement | null>(null);
	let listEl = $state<HTMLElement | null>(null);
	let sentinelEl = $state<HTMLDivElement | null>(null);
	const field = getFormFieldContext();
	const isInvalid = $derived(invalid ?? field?.invalid ?? false);
	const isRequired = $derived(required || (field?.required ?? false));
	const describedBy = $derived(joinIds(ariaDescribedBy, field?.describedBy));
	const visible = $derived(serverSearch ? items : filterComboboxItems(items, inputValue));
	const canClear = $derived(clearable && value !== '' && !disabled && !rest.readonly);
	/** Label of the last choice, for server search where `items` no longer holds it. */
	let chosen = $state<{ value: string; label: string } | undefined>();
	const selectedLabel = $derived(
		items.find((item) => item.value === value)?.label ??
			(chosen?.value === value ? chosen.label : '')
	);
	/** Text in the input: what the user types while the list is open, else the selected label. */
	let displayText = $state('');

	// While closed, the input always shows the selected label: after Escape or an outside
	// click without a choice, and when `value` or `items` change from outside (form reset).
	$effect(() => {
		const label = selectedLabel;
		if (!open) displayText = label;
	});

	function handleOpenChange(next: boolean): void {
		// A new search starts from the full list each time the list opens.
		if (!next) inputValue = '';
		if (next && errorMessage) onRetry?.();
		onOpenChange?.(next);
	}

	const loadingLabel = $derived(labels?.loading ?? 'Memuat');
	const loadingMoreLabel = $derived(labels?.loadingMore ?? 'Memuat lagi');
	const emptyLabel = $derived(labels?.empty ?? 'Tidak ada hasil');
	const retryLabel = $derived(labels?.retry ?? 'Coba lagi');
	/** Focus stays in the input, so loading and empty are announced from a live region. */
	const statusText = $derived(
		!open
			? ''
			: isLoading
				? loadingLabel
				: errorMessage
					? errorMessage
					: isLoadingMore
						? loadingMoreLabel
						: visible.length === 0
							? emptyLabel
							: ''
	);

	// Observe the sentinel at the end of the list to trigger loading the next page.
	// Re-runs when `visible.length` changes so a short page that already fits still triggers.
	$effect(() => {
		void visible.length;
		if (!open || !listEl || !sentinelEl || !hasMore || isLoading || isLoadingMore || errorMessage) {
			return;
		}
		if (typeof IntersectionObserver === 'undefined') return;
		const observer = new IntersectionObserver(
			(entries) => {
				if (entries.some((entry) => entry.isIntersecting)) {
					observer.disconnect();
					onLoadMore?.();
				}
			},
			{ root: listEl }
		);
		observer.observe(sentinelEl);
		return () => observer.disconnect();
	});

	/** bits-ui opens on a key press only; pasting or autofill opens the list too. */
	function handleInput(event: Event & { currentTarget: HTMLInputElement }): void {
		inputValue = event.currentTarget.value;
		displayText = inputValue;
		if (!open) {
			open = true;
			if (errorMessage) onRetry?.();
			onOpenChange?.(true);
		}
		// Emptying the text of an optional field clears its value at once, so choosing the same
		// item again is a new choice; a required field keeps its value until another is chosen.
		if (inputValue.trim() === '' && !isRequired && value !== '') {
			value = '';
			chosen = undefined;
			onValueChange?.('');
		}
	}

	function handleValueChange(next: string): void {
		const item = items.find((candidate) => candidate.value === next);
		chosen = item ? { value: item.value, label: item.label } : undefined;
		displayText = item?.label ?? '';
		inputValue = '';
		onValueChange?.(next);
	}

	/** The button removes itself, so focus goes back to the input. */
	function handleClear(): void {
		const wasOpen = open;
		open = false;
		value = '';
		chosen = undefined;
		inputValue = '';
		displayText = '';
		if (wasOpen) onOpenChange?.(false);
		onValueChange?.('');
		anchor?.querySelector('input')?.focus();
	}
</script>

<ComboboxPrimitive.Root
	type="single"
	bind:value
	bind:open
	{items}
	inputValue={displayText}
	allowDeselect={false}
	{disabled}
	required={isRequired}
	{name}
	onOpenChange={handleOpenChange}
	onValueChange={handleValueChange}
>
	<div
		bind:this={anchor}
		class={cn(
			'bg-surface text-ink flex h-9 items-center rounded-md border text-sm transition-colors',
			FIELD_FOCUS_RING,
			isInvalid ? FIELD_INVALID : 'border-line',
			!disabled && !isInvalid && 'hover:border-line-strong',
			disabled && 'cursor-not-allowed opacity-50',
			className
		)}
	>
		<ComboboxPrimitive.Input
			{...rest}
			id={id ?? field?.id}
			{placeholder}
			aria-invalid={isInvalid || undefined}
			aria-required={isRequired || undefined}
			aria-describedby={describedBy}
			oninput={handleInput}
			class="placeholder:text-ink-subtle px-control-x h-full min-w-0 flex-1 bg-transparent outline-none disabled:cursor-not-allowed"
		/>
		{#if canClear}
			<button
				type="button"
				aria-label={labels?.clear ?? 'Hapus pilihan'}
				onclick={handleClear}
				class={cn(
					'text-ink-muted hover:text-ink inline-flex size-8 shrink-0 cursor-pointer items-center justify-center rounded-md transition-colors',
					INSET_FOCUS_RING
				)}
			>
				<IconX class="size-4" aria-hidden="true" />
			</button>
		{/if}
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
	<span class="sr-only" role="status">{statusText}</span>
	<ComboboxPrimitive.Portal>
		<ComboboxPrimitive.Content
			bind:ref={listEl}
			customAnchor={anchor}
			sideOffset={4}
			aria-busy={isLoading || isLoadingMore || undefined}
			class={cn(
				FLOATING_SURFACE,
				'z-50 max-h-72 w-(--bits-combobox-anchor-width) min-w-40 overflow-y-auto p-1 outline-none'
			)}
		>
			{#if isLoading}
				<div
					class="gap-cozy text-ink-muted flex items-center px-2 py-1.5 text-sm"
					aria-hidden="true"
				>
					<IconLoader class="size-4 animate-spin" />
					{loadingLabel}
				</div>
			{:else if visible.length === 0 && errorMessage}
				<div class="gap-cozy flex items-center justify-between px-2 py-1.5 text-sm">
					<span class="text-danger-text min-w-0 flex-1">{errorMessage}</span>
					<button
						type="button"
						onclick={() => onRetry?.()}
						class={cn(
							'border-line text-ink hover:bg-surface-muted shrink-0 cursor-pointer rounded-md border px-2 py-1 text-xs font-medium transition-colors',
							INSET_FOCUS_RING
						)}
					>
						{retryLabel}
					</button>
				</div>
			{:else if visible.length === 0}
				<div class="text-ink-muted px-2 py-1.5 text-sm" aria-hidden="true">{emptyLabel}</div>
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
				{#if isLoadingMore}
					<div
						class="gap-cozy text-ink-muted flex items-center px-2 py-1.5 text-sm"
						aria-hidden="true"
					>
						<IconLoader class="size-4 animate-spin" />
						{loadingMoreLabel}
					</div>
				{:else if errorMessage}
					<div
						class="gap-cozy border-line mt-1 flex items-center justify-between border-t px-2 py-1.5 text-sm"
					>
						<span class="text-danger-text min-w-0 flex-1">{errorMessage}</span>
						<button
							type="button"
							onclick={() => onRetry?.()}
							class={cn(
								'border-line text-ink hover:bg-surface-muted shrink-0 cursor-pointer rounded-md border px-2 py-1 text-xs font-medium transition-colors',
								INSET_FOCUS_RING
							)}
						>
							{retryLabel}
						</button>
					</div>
				{:else if hasMore}
					<div bind:this={sentinelEl} class="h-px w-full shrink-0" aria-hidden="true"></div>
				{/if}
			{/if}
		</ComboboxPrimitive.Content>
	</ComboboxPrimitive.Portal>
</ComboboxPrimitive.Root>
