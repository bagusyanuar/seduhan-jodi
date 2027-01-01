<script module lang="ts">
	export type { QuantityFieldLabels, QuantityFieldProps } from './quantity-field.types';
	export {
		QUANTITY_MAX_INTEGER_DIGITS,
		formatQuantityInput,
		normalizeDecimalString,
		parseQuantityInput,
		type QuantityParseResult,
		type QuantityRejectReason
	} from './quantity-input';
</script>

<script lang="ts">
	import { tick } from 'svelte';
	import { cn } from '../../utils/cn';
	import { FIELD_FOCUS_RING, FIELD_INVALID } from '../../utils/interactive';
	import { deleteAcrossSeparator, getBeforeInputText } from '../../utils/number-input';
	import { getFormFieldContext, joinIds } from '../form-field/form-field.context';
	import {
		caretAcrossComma,
		deleteLeftKeepingComma,
		formatQuantityInput,
		formatQuantityTyping,
		fractionDigitCount,
		parseQuantityInput,
		quantityCaretPosition,
		trackComposedDecimal,
		type QuantityRejectReason
	} from './quantity-input';
	import type { QuantityFieldProps } from './quantity-field.types';

	const DEFAULT_LABELS: Record<QuantityRejectReason, string> = {
		fraction: 'Maksimal {n} angka di belakang koma',
		invalid: 'Teks yang ditempel bukan angka',
		tooLarge: 'Angka terlalu besar',
		negative: 'Jumlah tidak boleh minus'
	};

	let {
		value = $bindable<string>(''),
		maxFractionDigits = 4,
		allowNegative = false,
		unit,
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
	}: QuantityFieldProps = $props();

	const fallbackId = $props.id();
	const field = getFormFieldContext();
	const resolvedId = $derived(id ?? field?.id);
	const unitId = $derived(unit ? `${resolvedId ?? fallbackId}-unit` : undefined);
	const isInvalid = $derived(invalid ?? field?.invalid ?? false);
	const isRequired = $derived(Boolean(required) || (field?.required ?? false));
	const describedBy = $derived(joinIds(ariaDescribedBy, field?.describedBy, unitId));
	const clampedMaxFraction = $derived(Math.max(0, Math.min(4, Math.trunc(maxFractionDigits))));

	let inputEl: HTMLInputElement | undefined = $state();
	let displayText = $state('');
	let isFocused = $state(false);
	let rejectMessage = $state('');
	let lastCaret = 0;
	let isDispatchingSyntheticInput = false;
	let composition: { raw: string; typed: string } | null = null;
	const typingFractionLimit = $derived(
		Math.max(clampedMaxFraction, fractionDigitCount(displayText))
	);

	$effect(() => {
		const external = value;
		if (isFocused) {
			const parsed = parseQuantityInput(displayText, {
				allowNegative,
				maxFractionDigits: typingFractionLimit
			});
			if (parsed.ok && parsed.value === external) return;
			if (displayText.endsWith(',')) {
				const withoutComma = parseQuantityInput(displayText.slice(0, -1), {
					allowNegative,
					maxFractionDigits: typingFractionLimit
				});
				if (withoutComma.ok && withoutComma.value === external) return;
			}
		}
		displayText = formatQuantityInput(external);
	});

	function dispatchSyntheticInput(target: HTMLInputElement) {
		isDispatchingSyntheticInput = true;
		target.dispatchEvent(new Event('input', { bubbles: true }));
		isDispatchingSyntheticInput = false;
	}

	async function announceReject(reason: QuantityRejectReason) {
		const template = labels?.[reason] ?? DEFAULT_LABELS[reason];
		const message = template.replace('{n}', String(clampedMaxFraction));
		if (rejectMessage === message) {
			rejectMessage = '';
			await tick();
		}
		rejectMessage = message;
		onReject?.(reason);
	}

	async function applyFormatted(rawText: string, rawCaret: number, emitInput = false) {
		const formatted = formatQuantityTyping(rawText, {
			allowNegative,
			maxFractionDigits: typingFractionLimit
		});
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
			const nextCaret = quantityCaretPosition(
				rawText,
				rawCaret,
				formatted.display,
				formatted.autoZeroAdded
			);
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

		const movedCaret = caretAcrossComma(target.value, start, end, event.inputType);
		if (movedCaret !== null) {
			event.preventDefault();
			rejectMessage = '';
			target.setSelectionRange(movedCaret, movedCaret);
			lastCaret = movedCaret;
			return;
		}

		const leftDelete = deleteLeftKeepingComma(target.value, start, end, event.inputType);
		if (leftDelete) {
			event.preventDefault();
			rejectMessage = '';
			await applyFormatted(leftDelete.nextRaw, leftDelete.caret, true);
			return;
		}

		const sepDelete = deleteAcrossSeparator(target.value, start, end, event.inputType);
		if (sepDelete) {
			event.preventDefault();
			rejectMessage = '';
			const deletedCaret =
				event.inputType === 'deleteContentBackward' ? Math.max(0, start - 2) : start;
			await applyFormatted(sepDelete.nextRaw, deletedCaret, true);
			return;
		}

		if (event.inputType === 'insertFromPaste' || event.inputType === 'insertFromDrop') {
			event.preventDefault();
			const pasted = getBeforeInputText(event);
			const parsed = parseQuantityInput(pasted, {
				allowNegative,
				maxFractionDigits: clampedMaxFraction
			});
			if (!parsed.ok) {
				await announceReject(parsed.reason);
				return;
			}
			rejectMessage = '';
			value = parsed.value;
			const nextDisplay = formatQuantityInput(parsed.value);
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
			const nextRawCaret = hadMinus ? Math.max(0, start - 1) : start + 1;
			await applyFormatted(toggled, nextRawCaret, true);
			return;
		}

		if (event.inputType === 'insertText' && (event.data === ',' || event.data === '.')) {
			event.preventDefault();
			if (clampedMaxFraction === 0) return;
			const remaining = target.value.slice(0, start) + target.value.slice(end);
			if (remaining.includes(',')) return;
			rejectMessage = '';
			const withComma = `${target.value.slice(0, start)},${target.value.slice(end)}`;
			await applyFormatted(withComma, start + 1, true);
		}
	}

	async function processTextInput(target: HTMLInputElement, text = target.value) {
		rejectMessage = '';
		const caret = target.selectionStart ?? target.value.length;
		await applyFormatted(text, caret);
	}

	async function handleInput(event: Event & { currentTarget: EventTarget & HTMLInputElement }) {
		if (isDispatchingSyntheticInput) {
			oninput?.(event);
			return;
		}
		oninput?.(event);
		if (event instanceof InputEvent && event.isComposing) {
			trackComposition(event.currentTarget.value);
			return;
		}
		await processTextInput(event.currentTarget);
	}

	function trackComposition(next: string): string {
		const previous = composition ?? { raw: displayText, typed: displayText };
		const typed =
			typingFractionLimit > 0
				? trackComposedDecimal(previous.raw, previous.typed, next)
				: next.replace(/,/g, '.');
		composition = { raw: next, typed };
		return typed;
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
		const target = event.currentTarget;
		const typed = trackComposition(target.value);
		composition = null;
		await processTextInput(target, typed);
	}

	function handleFocus(event: FocusEvent & { currentTarget: EventTarget & HTMLInputElement }) {
		isFocused = true;
		onfocus?.(event);
	}

	function handleBlur(event: FocusEvent & { currentTarget: EventTarget & HTMLInputElement }) {
		isFocused = false;
		displayText = formatQuantityInput(value);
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
	<input
		bind:this={inputEl}
		type="text"
		inputmode={allowNegative ? 'text' : 'decimal'}
		autocomplete="off"
		value={displayText}
		id={resolvedId}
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
	{#if unit}
		<span id={unitId} class="text-ink-muted flex shrink-0 items-center select-none">{unit}</span>
	{/if}
	<span class="sr-only" aria-live="polite">{rejectMessage}</span>
</div>
