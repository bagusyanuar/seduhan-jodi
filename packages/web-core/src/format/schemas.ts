import { z } from 'zod';

export const decimalStringSchema = z.string().regex(/^-?\d+(\.\d+)?$/);

export const dateTimeStringSchema = z.iso.datetime({ offset: true });

export function parseDateTime(value: string): Date {
	if (!dateTimeStringSchema.safeParse(value).success) {
		throw new RangeError(`Invalid ISO date-time string: ${value}`);
	}
	const parsed = new Date(value);
	if (Number.isNaN(parsed.getTime())) {
		throw new RangeError(`Invalid ISO date-time string: ${value}`);
	}
	return parsed;
}
