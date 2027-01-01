<script module lang="ts">
	export type { MoneyFieldLabels, MoneyFieldProps } from './money-field.types';
	export {
		MONEY_MAX_DIGITS,
		formatMoneyInput,
		parseMoneyInput,
		type MoneyParseResult,
		type MoneyRejectReason
	} from './money-input';
</script>

<script lang="ts">
	import { tick } from 'svelte';
	import { cn } from '../../utils/cn';
	import { FIELD_FOCUS_RING, FIELD_INVALID } from '../../utils/interactive';
	import {
		caretAfterDigits,
		countDigitsBefore,
		deleteAcrossSeparator,
		getBeforeInputText
	} from '../../utils/number-input';
	import { getFormFieldContext, joinIds } from '../form-field/form-field.context';
	import {
		formatMoneyInput,
		formatMoneyTyping,
		parseMoneyInput,
		type MoneyRejectReason
	} from './money-input';
	import type { MoneyFieldProps } from './money-field.types';

	const DEFAULT_LABELS: Record<MoneyRejectReason, string> = {
		fraction: 'Nominal harus rupiah bulat',
		invalid: 'Teks yang ditempel bukan nominal',
		tooLarge: 'Nominal terlalu besar',
		negative: 'Nominal tidak boleh minus'
	};

	let {
		value = $bindable<number | null>(null),
		allowNegative = false,
		showCurrency = true,
		align = 'right',
		invalid,
		id,
		disabled,
		readonly,
		required,
		onReject,
		labels,
		class: className,
		'aria-describedby': ariaDescribedBy,
		oninput,
		onbeforeinput,
		oncompositionstart,
		oncompositionend,
		onfocus,
		onblur,
		...rest
	}: MoneyFieldProps = $props();

	const field = getFormFieldContext();
	const isInvalid = $derived(invalid ?? field?.invalid ?? false);
	const isRequired = $derived(Boolean(required) || (field?.required ?? false));
	const describedBy = $derived(joinIds(ariaDescribedBy, field?.describedBy));

	let inputEl: HTMLInputElement | undefined = $state();
	let displayText = $state(formatMoneyInput(value));
	let isFocused = $state(false);
	let rejectMessage = $state('');
	let lastCaret = 0;
	let isDispatchingSyntheticInput = false;

	$effect(() => {
		const external = value;
		if (isFocused) {
			const parsed = parseMoneyInput(displayText, { allowNegative });
			if (parsed.ok && parsed.value === external) return;
		}
		displayText = formatMoneyInput(external);
	});

	function dispatchSyntheticInput(target: HTMLInputElement) {
		isDispatchingSyntheticInput = true;
		target.dispatchEvent(new Event('input', { bubbles: true }));
		isDispatchingSyntheticInput = false;
	}

	async function announceReject(reason: MoneyRejectReason) {
		const message = labels?.[reason] ?? DEFAULT_LABELS[reason];
		if (rejectMessage === message) {
			rejectMessage = '';
			await tick();
		}
		rejectMessage = message;
		onReject?.(reason);
	}

	async function applyFormatted(
		rawText: string,
		digitsBefore: number,
		rawCaret: number,
		emitInput = false
	) {
		const formatted = formatMoneyTyping(rawText, { allowNegative });
		if (!formatted) {
			if (inputEl) {
				const prevCaret = Math.max(
					0,
					Math.min(
						displayText.length,
						lastCaret ?? rawCaret - Math.max(0, rawText.length - displayText.length)
					)
				);
				inputEl.value = displayText;
				await tick();
				inputEl.setSelectionRange(prevCaret, prevCaret);
			}
			return;
		}

		displayText = formatted.display;
		value = formatted.value;
		if (inputEl) {
			inputEl.value = formatted.display;
			const nextCaret = caretAfterDigits(formatted.display, digitsBefore);
			if (emitInput) {
				dispatchSyntheticInput(inputEl);
			}
			await tick();
			inputEl.setSelectionRange(nextCaret, nextCaret);
			lastCaret = nextCaret;
		}
	}

	async function handleBeforeInput(
		event: InputEvent & { currentTarget: EventTarget & HTMLInputElement }
	) {
		onbeforeinput?.(event);
		if (event.defaultPrevented || disabled || readonly || event.isComposing) return;

		const target = event.currentTarget;
		const start = target.selectionStart ?? target.value.length;
		const end = target.selectionEnd ?? target.value.length;
		lastCaret = start;

		const sepDelete = deleteAcrossSeparator(target.value, start, end, event.inputType);
		if (sepDelete) {
			event.preventDefault();
			rejectMessage = '';
			await applyFormatted(sepDelete.nextRaw, sepDelete.digitsBefore, start, true);
			return;
		}

		if (event.inputType === 'insertFromPaste' || event.inputType === 'insertFromDrop') {
			event.preventDefault();
			const pasted = getBeforeInputText(event);
			const parsed = parseMoneyInput(pasted, { allowNegative });
			if (!parsed.ok) {
				await announceReject(parsed.reason);
				return;
			}
			rejectMessage = '';
			value = parsed.value;
			const nextDisplay = formatMoneyInput(parsed.value);
			displayText = nextDisplay;
			target.value = nextDisplay;
			dispatchSyntheticInput(target);
			await tick();
			target.setSelectionRange(nextDisplay.length, nextDisplay.length);
			lastCaret = nextDisplay.length;
			return;
		}

		if (event.inputType === 'insertText' && event.data === '-') {
			event.preventDefault();
			if (!allowNegative) return;
			rejectMessage = '';
			const hadMinus = target.value.startsWith('-');
			const toggled = hadMinus ? target.value.slice(1) : `-${target.value}`;
			const digitsBefore = Math.max(
				0,
				countDigitsBefore(target.value, start) + (hadMinus ? -1 : 1)
			);
			await applyFormatted(toggled, digitsBefore, start, true);
		}
	}

	async function processTextInput(target: HTMLInputElement) {
		rejectMessage = '';
		const caret = target.selectionStart ?? target.value.length;
		const digitsBefore = countDigitsBefore(target.value, caret);
		await applyFormatted(target.value, digitsBefore, caret);
	}

	async function handleInput(event: Event & { currentTarget: EventTarget & HTMLInputElement }) {
		if (isDispatchingSyntheticInput) {
			oninput?.(event);
			return;
		}
		oninput?.(event);
		if (event instanceof InputEvent && event.isComposing) return;
		await processTextInput(event.currentTarget);
	}

	function handleCompositionStart(
		event: CompositionEvent & { currentTarget: EventTarget & HTMLInputElement }
	) {
		oncompositionstart?.(event);
		lastCaret = event.currentTarget.selectionStart ?? event.currentTarget.value.length;
	}

	async function handleCompositionEnd(
		event: CompositionEvent & { currentTarget: EventTarget & HTMLInputElement }
	) {
		oncompositionend?.(event);
		await processTextInput(event.currentTarget);
	}

	function handleFocus(event: FocusEvent & { currentTarget: EventTarget & HTMLInputElement }) {
		isFocused = true;
		onfocus?.(event);
	}

	function handleBlur(event: FocusEvent & { currentTarget: EventTarget & HTMLInputElement }) {
		isFocused = false;
		displayText = formatMoneyInput(value);
		onblur?.(event);
	}
</script>

<div
	aria-disabled={disabled || undefined}
	class={cn(
		'gap-tight bg-surface px-control-x text-ink flex h-9 items-center rounded-md border text-sm transition-colors',
		FIELD_FOCUS_RING,
		isInvalid ? FIELD_INVALID : 'border-line',
		!disabled && !isInvalid && 'hover:border-line-strong',
		disabled && 'cursor-not-allowed opacity-50',
		className
	)}
>
	{#if showCurrency}
		<span class="text-ink-muted flex shrink-0 items-center select-none" aria-hidden="true">Rp</span>
	{/if}
	<input
		bind:this={inputEl}
		type="text"
		inputmode={allowNegative ? 'text' : 'numeric'}
		autocomplete="off"
		value={displayText}
		id={id ?? field?.id}
		{disabled}
		{readonly}
		{required}
		aria-required={isRequired || undefined}
		aria-invalid={isInvalid || undefined}
		aria-describedby={describedBy}
		class={cn(
			'placeholder:text-ink-subtle h-full min-w-0 flex-1 bg-transparent tabular-nums outline-none disabled:cursor-not-allowed',
			align === 'left' ? 'text-left' : 'text-right'
		)}
		onbeforeinput={handleBeforeInput}
		oninput={handleInput}
		oncompositionstart={handleCompositionStart}
		oncompositionend={handleCompositionEnd}
		onfocus={handleFocus}
		onblur={handleBlur}
		{...rest}
	/>
	<span class="sr-only" aria-live="polite">{rejectMessage}</span>
</div>
