<script module lang="ts">
	export type { SearchFieldLabels, SearchFieldProps } from './search-field.types';
</script>

<script lang="ts">
	import IconSearch from '~icons/lucide/search';
	import IconX from '~icons/lucide/x';
	import { cn } from '../../utils/cn';
	import { INSET_FOCUS_RING } from '../../utils/interactive';
	import { getFormFieldContext } from '../form-field/form-field.context';
	import TextField from '../text-field/TextField.svelte';
	import type { SearchFieldProps } from './search-field.types';

	let {
		value = $bindable(''),
		placeholder = 'Cari',
		debounceMs = 300,
		onDebouncedChange,
		labels,
		disabled = false,
		readonly = false,
		'aria-label': ariaLabelProp,
		class: className,
		oninput: userOnInput,
		onkeydown: userOnKeyDown,
		...rest
	}: SearchFieldProps = $props();

	let wrapperEl: HTMLDivElement | undefined = $state();
	let timer: ReturnType<typeof setTimeout> | undefined;

	const field = getFormFieldContext();
	const ariaLabel = $derived(ariaLabelProp ?? (field ? undefined : (labels?.label ?? 'Cari')));
	const clearLabel = $derived(labels?.clear ?? 'Hapus pencarian');
	const hasValue = $derived((value ?? '') !== '');
	const canClear = $derived(hasValue && !disabled && !readonly);

	function clearPendingTimer() {
		if (timer !== undefined) {
			clearTimeout(timer);
			timer = undefined;
		}
	}

	function flushDebouncedChange(nextValue: string) {
		clearPendingTimer();
		onDebouncedChange?.(nextValue.trim());
	}

	$effect(() => {
		return () => {
			clearPendingTimer();
		};
	});

	function handleInput(
		event: Event & {
			currentTarget: EventTarget & HTMLInputElement;
		}
	) {
		userOnInput?.(event);
		const currentValue = event.currentTarget.value;
		clearPendingTimer();
		if (currentValue === '' || debounceMs <= 0) {
			onDebouncedChange?.(currentValue.trim());
			return;
		}
		timer = setTimeout(() => {
			timer = undefined;
			onDebouncedChange?.((value ?? '').trim());
		}, debounceMs);
	}

	function handleKeyDown(
		event: KeyboardEvent & {
			currentTarget: EventTarget & HTMLInputElement;
		}
	) {
		userOnKeyDown?.(event);
		if (event.key === 'Enter') {
			flushDebouncedChange(value ?? '');
		} else if (event.key === 'Escape' && hasValue && !readonly) {
			event.preventDefault();
			event.stopPropagation();
			value = '';
			flushDebouncedChange('');
		}
	}

	function handleClear() {
		if (!canClear) return;
		value = '';
		flushDebouncedChange('');
		wrapperEl?.querySelector('input')?.focus();
	}
</script>

<div
	bind:this={wrapperEl}
	class={cn('[&_input::-webkit-search-cancel-button]:appearance-none', className)}
>
	<TextField
		bind:value
		type="search"
		{placeholder}
		{disabled}
		{readonly}
		aria-label={ariaLabel}
		oninput={handleInput}
		onkeydown={handleKeyDown}
		{...rest}
	>
		{#snippet prefix()}
			<IconSearch class="size-4" aria-hidden="true" />
		{/snippet}
		{#snippet suffix()}
			{#if canClear}
				<button
					type="button"
					aria-label={clearLabel}
					onclick={handleClear}
					class={cn(
						'text-ink-muted hover:bg-surface-muted hover:text-ink -mr-3 inline-flex size-8 cursor-pointer items-center justify-center rounded-md transition-colors',
						INSET_FOCUS_RING
					)}
				>
					<IconX class="size-4" aria-hidden="true" />
				</button>
			{/if}
		{/snippet}
	</TextField>
</div>
