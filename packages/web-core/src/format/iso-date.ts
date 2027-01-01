import { z } from 'zod';

/** Tanggal kalender tanpa jam dan zona waktu, 'YYYY-MM-DD'. Timestamp tetap Date. */
export type IsoDate = string;

const ISO_DATE_PATTERN = /^\d{4}-\d{2}-\d{2}$/;

const mediumDateFormatter = new Intl.DateTimeFormat('id-ID', {
	day: 'numeric',
	month: 'short',
	year: 'numeric',
	timeZone: 'UTC'
});

const longDateFormatter = new Intl.DateTimeFormat('id-ID', {
	day: 'numeric',
	month: 'long',
	year: 'numeric',
	timeZone: 'UTC'
});

function toUtcCalendarDate(year: number, month: number, day: number): Date {
	const d = new Date(Date.UTC(year, month - 1, day));
	if (year < 100) {
		d.setUTCFullYear(year);
	}
	return d;
}

export function isIsoDate(value: unknown): value is IsoDate {
	if (typeof value !== 'string' || !ISO_DATE_PATTERN.test(value)) {
		return false;
	}
	const [yearStr, monthStr, dayStr] = value.split('-');
	const year = Number(yearStr);
	const month = Number(monthStr);
	const day = Number(dayStr);
	if (month < 1 || month > 12 || day < 1 || day > 31) {
		return false;
	}
	const d = toUtcCalendarDate(year, month, day);
	return d.getUTCFullYear() === year && d.getUTCMonth() === month - 1 && d.getUTCDate() === day;
}

const zodIsoDate = z.iso.date({ error: 'Tanggal tidak valid' });

/** DTO dan field form wajib. '' -> "Wajib diisi", format atau tanggal salah -> "Tanggal tidak valid". Tetap string, tanpa transform. */
export const isoDateSchema: z.ZodType<IsoDate> = z
	.string()
	.min(1, 'Wajib diisi')
	.pipe(zodIsoDate)
	.refine(isIsoDate, { error: 'Tanggal tidak valid' });

/** Field form opsional: '' atau IsoDate. Mapper input ke DTO mengubah '' menjadi null. */
export const optionalIsoDateSchema: z.ZodType<IsoDate> = z.union([
	z.literal(''),
	isoDateSchema
]);

export function parseIsoDate(value: string | null | undefined): IsoDate | undefined {
	if (value == null) {
		return undefined;
	}
	const trimmed = value.trim();
	return isIsoDate(trimmed) ? trimmed : undefined;
}

export function formatDate(value: IsoDate, style: 'medium' | 'long' = 'medium'): string {
	if (!isIsoDate(value)) {
		throw new RangeError(`Invalid ISO date string: ${String(value)}`);
	}
	const [yearStr, monthStr, dayStr] = value.split('-');
	const d = toUtcCalendarDate(Number(yearStr), Number(monthStr), Number(dayStr));
	return style === 'long' ? longDateFormatter.format(d) : mediumDateFormatter.format(d);
}

export function toIsoDate(value: Date): IsoDate {
	if (Number.isNaN(value.getTime())) {
		throw new RangeError('Invalid Date');
	}
	const year = String(value.getFullYear()).padStart(4, '0');
	const month = String(value.getMonth() + 1).padStart(2, '0');
	const day = String(value.getDate()).padStart(2, '0');
	return `${year}-${month}-${day}`;
}

export function todayIsoDate(now: Date = new Date()): IsoDate {
	return toIsoDate(now);
}
