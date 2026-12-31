const idrFormatter = new Intl.NumberFormat('id-ID', {
	style: 'currency',
	currency: 'IDR',
	maximumFractionDigits: 0
});

export function formatIdr(amount: number): string {
	if (!Number.isSafeInteger(amount)) {
		throw new RangeError(`Expected a safe integer for IDR amount, received ${String(amount)}`);
	}
	return idrFormatter.format(amount);
}
