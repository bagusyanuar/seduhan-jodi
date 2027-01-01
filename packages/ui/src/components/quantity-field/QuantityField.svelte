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
	import { FIELD_FOCUS_RING } from '../../utils/interactive';
	import {
		caretAfterDigits,
		countDigitsBefore,
		deleteAcrossSeparator,
		getBeforeInputText
	} from '../../utils/number-input';
	import { getFormFieldContext, joinIds } from '../form-field/form-field.context';
	import {
		formatQuantityInput,
		formatQuantityTyping,
		parseQuantityInput,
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

	$effect(() => {
		const external = value;
		if (isFocused) {
			const parsed = parseQuantityInput(displayText, {
				allowNegative,
				maxFractionDigits: clampedMaxFraction
			});
			if (parsed.ok && parsed.value === external) return;
			if (displayText.endsWith(',')) {
				const withoutComma = parseQuantityInput(displayText.slice(0, -1), {
					allowNegative,
					maxFractionDigits: clampedMaxFraction
				});
				if (withoutComma.ok && withoutComma.value === external) return;
			}
		}
		displayText = formatQuantityInput(external, clampedMaxFraction);
	});

	async function applyFormatted(
		rawText: string,
		digitsBefore: number,
		placedDecimalComma = false
	) {
		const formatted = formatQuantityTyping(rawText, {
			allowNegative,
			maxFractionDigits: clampedMaxFraction
		});
		if (!formatted) {
			if (inputEl) {
				inputEl.value = displayText;
			}
			return;
		}

		displayText = formatted.display;
		value = formatted.value;
		if (inputEl) {
			inputEl.value = formatted.display;
			let nextCaret = caretAfterDigits(formatted.display, digitsBefore);
			if (placedDecimalComma && formatted.display[nextCaret] === ',') {
				nextCaret++;
			}
			await tick();
			inputEl.setSelectionRange(nextCaret, nextCaret);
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

		const sepDelete = deleteAcrossSeparator(target.value, start, end, event.inputType);
		if (sepDelete) {
			event.preventDefault();
			await applyFormatted(sepDelete.nextRaw, sepDelete.digitsBefore);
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
				const template = labels?.[parsed.reason] ?? DEFAULT_LABELS[parsed.reason];
				rejectMessage = template.replace('{n}', String(clampedMaxFraction));
				onReject?.(parsed.reason);
				return;
			}
			rejectMessage = '';
			value = parsed.value;
			const nextDisplay = formatQuantityInput(parsed.value, clampedMaxFraction);
			displayText = nextDisplay;
			target.value = nextDisplay;
			await tick();
			target.setSelectionRange(nextDisplay.length, nextDisplay.length);
			return;
		}

		if (event.inputType === 'insertText' && event.data === '-') {
			event.preventDefault();
			if (!allowNegative) return;
			const hadMinus = target.value.startsWith('-');
			const toggled = hadMinus ? target.value.slice(1) : `-${target.value}`;
			const digitsBefore = Math.max(
				0,
				countDigitsBefore(target.value, start) + (hadMinus ? -1 : 1)
			);
			await applyFormatted(toggled, digitsBefore);
			return;
		}

		if (event.inputType === 'insertText' && (event.data === ',' || event.data === '.')) {
			event.preventDefault();
			if (clampedMaxFraction === 0) return;
			const remaining = target.value.slice(0, start) + target.value.slice(end);
			if (remaining.includes(',')) return;
			const withComma = `${target.value.slice(0, start)},${target.value.slice(end)}`;
			const digitsBefore = countDigitsBefore(target.value, start);
			await applyFormatted(withComma, digitsBefore, true);
		}
	}

	async function handleInput(
		event: Event & { currentTarget: EventTarget & HTMLInputElement }
	) {
		oninput?.(event);
		if (event instanceof InputEvent && event.isComposing) return;

		const target = event.currentTarget;
		const caret = target.selectionStart ?? target.value.length;
		const digitsBefore = countDigitsBefore(target.value, caret);
		const placedComma = caret > 0 && target.value[caret - 1] === ',';
		await applyFormatted(target.value, digitsBefore, placedComma);
	}

	function handleFocus(event: FocusEvent & { currentTarget: EventTarget & HTMLInputElement }) {
		isFocused = true;
		onfocus?.(event);
	}

	function handleBlur(event: FocusEvent & { currentTarget: EventTarget & HTMLInputElement }) {
		isFocused = false;
		displayText = formatQuantityInput(value, clampedMaxFraction);
		onblur?.(event);
	}
</script>

<div
	aria-disabled={disabled || undefined}
	class={cn(
		'gap-tight bg-surface px-control-x text-ink flex h-9 items-center rounded-md border text-sm transition-colors',
		FIELD_FOCUS_RING,
		isInvalid ? 'border-danger-line' : 'border-line',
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
		onfocus={handleFocus}
		onblur={handleBlur}
		{...rest}
	/>
	{#if unit}
		<span id={unitId} class="text-ink-muted flex shrink-0 items-center select-none">{unit}</span>
	{/if}
	<span class="sr-only" aria-live="polite">{rejectMessage}</span>
</div>
