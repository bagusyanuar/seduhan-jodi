import { z } from 'zod';
import { decimalStringSchema } from './schemas';

function isPositiveDecimalString(value: string): boolean {
	if (value.startsWith('-')) {
		return false;
	}
	return /[1-9]/.test(value);
}

/** Decimal string > 0. '' -> "Wajib diisi", 0 atau minus -> "Harus lebih dari 0". */
export const positiveDecimalStringSchema: z.ZodString = z
	.string()
	.superRefine((value, ctx) => {
		if (value.length === 0) {
			ctx.addIssue({
				code: 'custom',
				message: 'Wajib diisi'
			});
			return;
		}
		const parsed = decimalStringSchema.safeParse(value);
		if (!parsed.success) {
			for (const issue of parsed.error.issues) {
				ctx.addIssue({
					code: 'custom',
					message: issue.message
				});
			}
			return;
		}
		if (!isPositiveDecimalString(value)) {
			ctx.addIssue({
				code: 'custom',
				message: 'Harus lebih dari 0'
			});
		}
	});
