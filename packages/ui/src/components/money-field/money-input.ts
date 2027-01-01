export type MoneyRejectReason = 'fraction' | 'invalid' | 'tooLarge' | 'negative';

export type MoneyParseResult =
	{ ok: true; value: number | null } | { ok: false; reason: MoneyRejectReason };

export const MONEY_MAX_DIGITS = 15;

const moneyFormatter = new Intl.NumberFormat('id-ID', {
	maximumFractionDigits: 0
});

const THOUSANDS_RE = /^\d{1,3}(\.\d{3})*$/;
const DIGITS_RE = /^\d+$/;
const DOT_FRACTION_RE = /^\d+\.\d{1,2}$/;

/** Formats an integer rupiah amount in `id-ID` grouping, or `''` when null. */
export function formatMoneyInput(value: number | null): string {
	if (value === null) return '';
	if (value === 0) return '0';
	return moneyFormatter.format(value);
}

/** Parses pasted or external text into an integer rupiah amount according to contract 5.2. */
export function parseMoneyInput(
	text: string,
	options: { allowNegative: boolean }
): MoneyParseResult {
	let cleaned = text.trim().replace(/[ \u00A0]+/g, '');
	cleaned = cleaned.replace(/^(?:rp\.?|idr)/i, '').replace(/^(-)(?:rp\.?|idr)/i, '$1');

	if (cleaned === '') {
		return { ok: true, value: null };
	}

	const isNegative = cleaned.startsWith('-');
	if (isNegative) {
		if (!options.allowNegative) {
			return { ok: false, reason: 'negative' };
		}
		cleaned = cleaned.slice(1);
		if (cleaned === '') {
			return { ok: true, value: null };
		}
	}

	if (cleaned.includes('-')) {
		return { ok: false, reason: 'invalid' };
	}

	const commaParts = cleaned.split(',');
	if (commaParts.length > 2) {
		return { ok: false, reason: 'invalid' };
	}

	const intPart = commaParts[0] ?? '';
	if (commaParts.length === 2) {
		const fracPart = commaParts[1] ?? '';
		if (!DIGITS_RE.test(fracPart)) {
			return { ok: false, reason: 'invalid' };
		}
		if (!/^0+$/.test(fracPart)) {
			return { ok: false, reason: 'fraction' };
		}
	}

	if (!THOUSANDS_RE.test(intPart) && !DIGITS_RE.test(intPart)) {
		if (commaParts.length === 1 && DOT_FRACTION_RE.test(intPart)) {
			const dotIdx = intPart.indexOf('.');
			const afterDot = intPart.slice(dotIdx + 1);
			if (!/^0+$/.test(afterDot)) {
				return { ok: false, reason: 'fraction' };
			}
		}
		return { ok: false, reason: 'invalid' };
	}

	const digitsOnly = intPart.replace(/\./g, '').replace(/^0+/, '') || '0';
	if (digitsOnly.length > MONEY_MAX_DIGITS) {
		return { ok: false, reason: 'tooLarge' };
	}

	const num = Number(digitsOnly);
	return {
		ok: true,
		value: isNegative && num !== 0 ? -num : num
	};
}

/**
 * Formats raw typed input for MoneyField, returning `null` if the digit limit is exceeded
 * so the caller can keep the previous text.
 */
export function formatMoneyTyping(
	rawText: string,
	options: { allowNegative: boolean }
): { display: string; value: number | null } | null {
	const hasMinus = options.allowNegative && rawText.includes('-');
	let digits = rawText.replace(/\D/g, '');

	if (digits === '') {
		return {
			display: hasMinus ? '-' : '',
			value: null
		};
	}

	digits = digits.replace(/^0+/, '') || '0';
	if (digits.length > MONEY_MAX_DIGITS) {
		return null;
	}

	const num = Number(digits);
	const signed = hasMinus && num !== 0 ? -num : num;
	return {
		display: hasMinus && num === 0 ? '-0' : formatMoneyInput(signed),
		value: signed
	};
}
