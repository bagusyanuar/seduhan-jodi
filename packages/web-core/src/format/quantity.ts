const DECIMAL_PATTERN = /^-?\d+(\.\d+)?$/;

export function formatQuantity(value: string, maxFractionDigits = 4): string {
	if (!DECIMAL_PATTERN.test(value)) {
		throw new RangeError(`Invalid decimal string: ${value}`);
	}
	if (!Number.isInteger(maxFractionDigits) || maxFractionDigits < 0) {
		throw new RangeError(`Invalid maxFractionDigits: ${String(maxFractionDigits)}`);
	}

	const isNegative = value.startsWith('-');
	const unsigned = isNegative ? value.slice(1) : value;
	const dotIndex = unsigned.indexOf('.');
	let intPart = dotIndex === -1 ? unsigned : unsigned.slice(0, dotIndex);
	let fracPart = dotIndex === -1 ? '' : unsigned.slice(dotIndex + 1);

	if (fracPart.length > maxFractionDigits) {
		const roundDigit = fracPart[maxFractionDigits];
		const keptFrac = fracPart.slice(0, maxFractionDigits);
		const digits = (intPart + keptFrac).split('');

		if (roundDigit !== undefined && roundDigit >= '5') {
			let carry = 1;
			for (let i = digits.length - 1; i >= 0 && carry > 0; i--) {
				const sum = digits[i]!.charCodeAt(0) - 48 + carry;
				if (sum >= 10) {
					digits[i] = '0';
					carry = 1;
				} else {
					digits[i] = String.fromCharCode(48 + sum);
					carry = 0;
				}
			}
			if (carry > 0) {
				digits.unshift('1');
			}
		}

		const splitAt = digits.length - maxFractionDigits;
		intPart = digits.slice(0, splitAt).join('');
		fracPart = digits.slice(splitAt).join('');
	}

	intPart = intPart.replace(/^0+(?=\d)/, '');
	fracPart = fracPart.replace(/0+$/, '');

	const groupedInt = intPart.replace(/\B(?=(\d{3})+(?!\d))/g, '.');
	const sign = isNegative && (intPart !== '0' || fracPart !== '') ? '-' : '';

	return fracPart === '' ? `${sign}${groupedInt}` : `${sign}${groupedInt},${fracPart}`;
}
