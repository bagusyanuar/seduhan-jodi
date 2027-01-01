import { NetworkError, ValidationError } from '@seduhan/web-core';
import { defaults } from 'sveltekit-superforms';
import { zod4 } from 'sveltekit-superforms/adapters';
import { describe, expect, it } from 'vitest';
import { z } from 'zod';
import { applyServerErrors } from './apply-server-errors';

const schema = z.object({
	name: z.string(),
	unitPrice: z.number(),
	items: z.array(z.object({ unitPrice: z.number() }))
});

function validation(fieldErrors: Record<string, string[]>): ValidationError {
	return new ValidationError({
		code: 'VALIDATION_ERROR',
		message: 'Data tidak valid',
		status: 422,
		fieldErrors
	});
}

describe('applyServerErrors', () => {
	it('puts a known field error on the form, converting snake_case to camelCase', () => {
		const form = defaults(zod4(schema));
		const rest = applyServerErrors(form, validation({ unit_price: ['wajib diisi'] }));
		expect(form.errors.unitPrice).toEqual(['wajib diisi']);
		expect(form.valid).toBe(false);
		expect(rest).toEqual([]);
	});

	it('puts an error of an array row on that row', () => {
		const form = defaults(zod4(schema), { items: [{ unitPrice: 0 }] } as never);
		applyServerErrors(form, validation({ 'items.0.unit_price': ['harus positif'] }));
		expect(form.errors.items?.[0]?.unitPrice).toEqual(['harus positif']);
	});

	it('puts an array-level error under _errors', () => {
		const form = defaults(zod4(schema));
		const rest = applyServerErrors(form, validation({ items: ['minimal 1 baris'] }));
		expect(form.errors.items?._errors).toEqual(['minimal 1 baris']);
		expect(rest).toEqual([]);
	});

	it('keeps both array-level and row errors regardless of key order', () => {
		const arrayFirst = defaults(zod4(schema), { items: [{ unitPrice: 0 }] } as never);
		applyServerErrors(
			arrayFirst,
			validation({ items: ['minimal 1 baris'], 'items.0.unit_price': ['harus positif'] })
		);
		expect(arrayFirst.errors.items?._errors).toEqual(['minimal 1 baris']);
		expect(arrayFirst.errors.items?.[0]?.unitPrice).toEqual(['harus positif']);

		const rowFirst = defaults(zod4(schema), { items: [{ unitPrice: 0 }] } as never);
		applyServerErrors(
			rowFirst,
			validation({ 'items.0.unit_price': ['harus positif'], items: ['minimal 1 baris'] })
		);
		expect(rowFirst.errors.items?._errors).toEqual(['minimal 1 baris']);
		expect(rowFirst.errors.items?.[0]?.unitPrice).toEqual(['harus positif']);
	});

	it('returns a field the form does not have as "Label: pesan", with the key as fallback label', () => {
		const form = defaults(zod4(schema));
		const rest = applyServerErrors(
			form,
			validation({ tax_id: ['tidak valid'], note: ['terlalu panjang'] }),
			{
				labels: { taxId: 'NPWP' }
			}
		);
		expect(rest).toEqual(['NPWP: tidak valid', 'note: terlalu panjang']);
	});

	it('lets keyMap override the conversion', () => {
		const form = defaults(zod4(schema));
		applyServerErrors(form, validation({ full_name: ['wajib'] }), {
			keyMap: { full_name: 'name' }
		});
		expect(form.errors.name).toEqual(['wajib']);
	});

	it('ignores an error that is not a validation error', () => {
		const form = defaults(zod4(schema));
		const rest = applyServerErrors(form, new NetworkError({ code: 'NETWORK_ERROR', message: 'x' }));
		expect(rest).toEqual([]);
		expect(form.valid).toBe(false);
	});
});
