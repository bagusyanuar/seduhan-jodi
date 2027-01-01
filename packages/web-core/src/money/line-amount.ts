const DECIMAL_PATTERN = /^-?\d+(\.\d+)?$/;
const MAX_SAFE_BIGINT = BigInt(Number.MAX_SAFE_INTEGER);
const MIN_SAFE_BIGINT = BigInt(Number.MIN_SAFE_INTEGER);

/** jumlah × harga, dibulatkan half up (menjauhi nol) ke rupiah, dihitung dengan BigInt (BR-CORE-PROCUREMENT-012). null bila jumlah bukan decimal string atau hasil di luar safe integer. */
export function lineAmount(quantity: string, unitPrice: number): number | null {
	if (!Number.isSafeInteger(unitPrice)) {
		throw new RangeError(`unitPrice must be a safe integer: ${unitPrice}`);
	}
	if (!DECIMAL_PATTERN.test(quantity)) {
		return null;
	}

	const qtyNegative = quantity.startsWith('-');
	const unsigned = qtyNegative ? quantity.slice(1) : quantity;
	const [intPart, fracPart = ''] = unsigned.split('.');

	const scale = 10n ** BigInt(fracPart.length);
	const absScaledQty = BigInt(`${intPart}${fracPart}`);
	const absPrice = BigInt(Math.abs(unitPrice));
	const absProduct = absScaledQty * absPrice;
	const absRounded = (absProduct + scale / 2n) / scale;

	if (absRounded === 0n) {
		return 0;
	}
	if (absRounded > MAX_SAFE_BIGINT) {
		return null;
	}

	const resultNegative = qtyNegative !== (unitPrice < 0);
	return Number(resultNegative ? -absRounded : absRounded);
}

/** Jumlah nilai baris; baris null dilewati. Mengembalikan null bila ada elemen bukan safe integer atau total di luar safe integer. */
export function sumLineAmounts(amounts: (number | null)[]): number | null {
	let total = 0n;
	for (const amount of amounts) {
		if (amount === null) {
			continue;
		}
		if (!Number.isSafeInteger(amount)) {
			return null;
		}
		total += BigInt(amount);
	}
	if (total > MAX_SAFE_BIGINT || total < MIN_SAFE_BIGINT) {
		return null;
	}
	return Number(total);
}
