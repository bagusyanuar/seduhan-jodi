import { caretAfterDigits, countDigitsBefore } from '../../utils/number-input';

export type QuantityRejectReason = 'fraction' | 'invalid' | 'tooLarge' | 'negative';

export type QuantityParseResult =
	{ ok: true; value: string } | { ok: false; reason: QuantityRejectReason };

export const QUANTITY_MAX_INTEGER_DIGITS = 10;

const THOUSANDS_RE = /^\d{1,3}(\.\d{3})*$/;
const DIGITS_RE = /^\d+$/;

/** Normalizes a canonical decimal string: no leading/trailing zeros, `-0` becomes `0`, `.5` becomes `0.5`. */
export function normalizeDecimalString(value: string): string {
	const trimmed = value.trim();
	if (trimmed === '' || trimmed === '-') return '';

	const isNegative = trimmed.startsWith('-');
	const body = isNegative ? trimmed.slice(1) : trimmed;
	const [rawInt = '', rawFrac] = body.split('.');

	const intPart = rawInt.replace(/^0+/, '') || '0';
	const fracPart = rawFrac !== undefined ? rawFrac.replace(/0+$/, '') : '';
	const unsigned = fracPart.length > 0 ? `${intPart}.${fracPart}` : intPart;

	if (unsigned === '0') return '0';
	return isNegative ? `-${unsigned}` : unsigned;
}

/** Returns the number of fraction digits after `,` in a display string, or `0` without `,`. */
export function fractionDigitCount(text: string): number {
	const commaIdx = text.indexOf(',');
	if (commaIdx === -1) return 0;
	return text.length - commaIdx - 1;
}

/**
 * Returns the caret position when Backspace/Delete is pressed right next to a `,` that still has
 * fraction digits, or `null` for any other deletion. Deleting that `,` would merge the fraction
 * into the integer part (`2,5` to `25`), so only the caret moves across it.
 */
export function caretAcrossComma(
	text: string,
	selectionStart: number,
	selectionEnd: number,
	inputType: string
): number | null {
	if (selectionStart !== selectionEnd || fractionDigitCount(text) === 0) return null;

	const commaIdx = text.indexOf(',');
	if (inputType === 'deleteContentBackward' && selectionStart === commaIdx + 1) return commaIdx;
	if (inputType === 'deleteContentForward' && selectionStart === commaIdx) return commaIdx + 1;
	return null;
}

const DELETE_TO_LEFT_TYPES = [
	'deleteWordBackward',
	'deleteSoftLineBackward',
	'deleteHardLineBackward'
];

/**
 * Returns the next raw text when a word or line deletion to the left starts inside the fraction
 * and would remove the `,` while digits remain after the caret, or `null` for any other deletion.
 * The `,` and the minus sign stay, so the remaining digits never become the integer part.
 */
export function deleteLeftKeepingComma(
	text: string,
	selectionStart: number,
	selectionEnd: number,
	inputType: string
): { nextRaw: string; caret: number } | null {
	if (selectionStart !== selectionEnd || !DELETE_TO_LEFT_TYPES.includes(inputType)) return null;

	const commaIdx = text.indexOf(',');
	if (commaIdx === -1 || selectionStart <= commaIdx || selectionStart >= text.length) return null;

	const sign = text.startsWith('-') ? '-' : '';
	return { nextRaw: `${sign},${text.slice(selectionStart)}`, caret: sign.length };
}

/** Formats a canonical decimal string using `id-ID` grouping without float rounding. */
export function formatQuantityInput(value: string): string {
	const normalized = normalizeDecimalString(value);
	if (normalized === '') return '';

	const formatter = new Intl.NumberFormat('id-ID', {
		maximumFractionDigits: 20
	});
	return formatter.format(normalized as Intl.StringNumericLiteral);
}

/** Parses pasted or external text into a canonical decimal string according to contract 5.3. */
export function parseQuantityInput(
	text: string,
	options: { allowNegative: boolean; maxFractionDigits: number }
): QuantityParseResult {
	let cleaned = text.trim().replace(/[ \u00A0]+/g, '');
	if (cleaned === '') {
		return { ok: true, value: '' };
	}

	const isNegative = cleaned.startsWith('-');
	if (isNegative) {
		if (!options.allowNegative) {
			return { ok: false, reason: 'negative' };
		}
		cleaned = cleaned.slice(1);
		if (cleaned === '') {
			return { ok: true, value: '' };
		}
	}

	if (cleaned.includes('-') || !/^[\d.,]+$/.test(cleaned)) {
		return { ok: false, reason: 'invalid' };
	}

	let intDigits: string;
	let fracDigits = '';

	if (cleaned.includes(',')) {
		const commaParts = cleaned.split(',');
		if (commaParts.length > 2) {
			return { ok: false, reason: 'invalid' };
		}
		const [rawInt = '', rawFrac = ''] = commaParts;
		if (!DIGITS_RE.test(rawFrac)) {
			return { ok: false, reason: 'invalid' };
		}
		if (rawInt !== '' && !THOUSANDS_RE.test(rawInt) && !DIGITS_RE.test(rawInt)) {
			return { ok: false, reason: 'invalid' };
		}
		intDigits = rawInt === '' ? '0' : rawInt.replace(/\./g, '');
		fracDigits = rawFrac;
	} else {
		const dotParts = cleaned.split('.');
		if (dotParts.length === 1) {
			intDigits = dotParts[0] ?? '';
		} else if (dotParts.length === 2) {
			const [left = '', right = ''] = dotParts;
			if (!DIGITS_RE.test(right)) {
				return { ok: false, reason: 'invalid' };
			}
			if (left === '' || /^0+$/.test(left)) {
				intDigits = left === '' ? '0' : left;
				fracDigits = right;
			} else if (right.length === 3) {
				if (!/^\d{1,3}$/.test(left)) {
					return { ok: false, reason: 'invalid' };
				}
				intDigits = `${left}${right}`;
			} else {
				intDigits = left;
				fracDigits = right;
			}
		} else {
			if (!/^\d{1,3}(\.\d{3})+$/.test(cleaned)) {
				return { ok: false, reason: 'invalid' };
			}
			intDigits = cleaned.replace(/\./g, '');
		}
	}

	if (fracDigits.length > options.maxFractionDigits) {
		return { ok: false, reason: 'fraction' };
	}

	const trimmedInt = intDigits.replace(/^0+/, '') || '0';
	if (trimmedInt.length > QUANTITY_MAX_INTEGER_DIGITS) {
		return { ok: false, reason: 'tooLarge' };
	}

	const rawCanonical = fracDigits
		? `${isNegative ? '-' : ''}${trimmedInt}.${fracDigits}`
		: `${isNegative ? '-' : ''}${trimmedInt}`;

	return {
		ok: true,
		value: normalizeDecimalString(rawCanonical)
	};
}

/**
 * Formats raw typed input for QuantityField (where `.` or `,` starts the decimal part),
 * returning `null` if integer or fraction digit limits are exceeded.
 */
export function formatQuantityTyping(
	rawText: string,
	options: { allowNegative: boolean; maxFractionDigits: number }
): { display: string; value: string; autoZeroAdded: boolean } | null {
	const hasMinus = options.allowNegative && rawText.includes('-');
	const sanitized = rawText.replace(/[^\d.,]/g, '');

	if (sanitized === '') {
		return {
			display: hasMinus ? '-' : '',
			value: '',
			autoZeroAdded: false
		};
	}

	// Dots typed by the user are converted to ',' in beforeinput, so '.' here is always a thousand separator.
	const commaIdx = sanitized.indexOf(',');
	let rawInt: string;
	let rawFrac = '';
	let hasDecimal = false;

	if (commaIdx !== -1) {
		hasDecimal = true;
		rawInt = sanitized.slice(0, commaIdx).replace(/\D/g, '');
		rawFrac = sanitized.slice(commaIdx + 1).replace(/\D/g, '');
	} else {
		rawInt = sanitized.replace(/\D/g, '');
	}

	if (options.maxFractionDigits === 0) {
		hasDecimal = false;
		rawFrac = '';
	}

	if (rawFrac.length > options.maxFractionDigits) {
		return null;
	}

	const autoZeroAdded = rawInt === '' && hasDecimal;
	const trimmedInt = rawInt === '' ? (hasDecimal ? '0' : '') : rawInt.replace(/^0+/, '') || '0';
	if (trimmedInt.length > QUANTITY_MAX_INTEGER_DIGITS) {
		return null;
	}

	if (trimmedInt === '' && !hasDecimal) {
		return {
			display: hasMinus ? '-' : '',
			value: '',
			autoZeroAdded: false
		};
	}

	const groupedInt =
		trimmedInt === ''
			? '0'
			: new Intl.NumberFormat('id-ID', { maximumFractionDigits: 0 }).format(
					trimmedInt as Intl.StringNumericLiteral
				);

	const signPrefix = hasMinus ? '-' : '';
	const display = hasDecimal
		? `${signPrefix}${groupedInt},${rawFrac}`
		: `${signPrefix}${groupedInt}`;
	const canonicalRaw =
		rawFrac.length > 0 ? `${signPrefix}${trimmedInt}.${rawFrac}` : `${signPrefix}${trimmedInt}`;

	return {
		display,
		value: normalizeDecimalString(canonicalRaw),
		autoZeroAdded
	};
}

/** Computes the caret index in `display` from raw input text, caret, and auto-zero state. */
export function quantityCaretPosition(
	rawText: string,
	rawCaret: number,
	display: string,
	autoZeroAdded: boolean
): number {
	const clamped = Math.max(0, Math.min(rawCaret, rawText.length));
	const leftOfCaret = rawText.slice(0, clamped);
	const commaPosInRaw = leftOfCaret.indexOf(',');
	const displayCommaIdx = display.indexOf(',');

	if (commaPosInRaw !== -1 && displayCommaIdx !== -1) {
		const fracDigitsBefore = countDigitsBefore(
			leftOfCaret.slice(commaPosInRaw + 1),
			leftOfCaret.length
		);
		return Math.min(display.length, displayCommaIdx + 1 + fracDigitsBefore);
	}

	const digitsBefore = countDigitsBefore(leftOfCaret, leftOfCaret.length) + (autoZeroAdded ? 1 : 0);
	const nextCaret = caretAfterDigits(display, digitsBefore);
	return displayCommaIdx !== -1 ? Math.min(nextCaret, displayCommaIdx) : nextCaret;
}

/**
 * Follows one step of an IME composition, where `beforeinput` cannot turn a typed `.` into `,`.
 * `typed` is `previous` with its decimal dots already turned into `,` (same length). Only dots
 * inserted between `previous` and `next` become `,`, so existing thousand separators stay.
 * When the kept text already has a `,`, an inserted separator becomes `.`, which formatting drops.
 */
export function trackComposedDecimal(previous: string, typed: string, next: string): string {
	const shortest = Math.min(previous.length, next.length);
	let prefix = 0;
	while (prefix < shortest && previous[prefix] === next[prefix]) prefix++;

	let suffix = 0;
	while (
		suffix < shortest - prefix &&
		previous[previous.length - 1 - suffix] === next[next.length - 1 - suffix]
	) {
		suffix++;
	}

	const before = typed.slice(0, prefix);
	const after = typed.slice(typed.length - suffix);
	const separator = before.includes(',') || after.includes(',') ? '.' : ',';
	return before + next.slice(prefix, next.length - suffix).replace(/[.,]/g, separator) + after;
}
