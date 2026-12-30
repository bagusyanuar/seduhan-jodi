import { describe, expect, test } from 'vitest';
import { toFieldErrors } from './field-errors';

describe('toFieldErrors', () => {
	test('converts snake_case segments including digits and preserves camelCase and array indices', () => {
		const res = toFieldErrors(
			{
				base_price: ['harus positif'],
				address_line_1: ['wajib diisi'],
				alreadyCamelCase: ['tidak valid'],
				'items.0.unit_price': ['minimal 1']
			},
			['basePrice', 'addressLine1', 'alreadyCamelCase', 'items']
		);

		expect(res).toEqual({
			fields: {
				basePrice: ['harus positif'],
				addressLine1: ['wajib diisi'],
				alreadyCamelCase: ['tidak valid'],
				'items.0.unitPrice': ['minimal 1']
			},
			unmatched: []
		});
	});

	test('keyMap with raw key wins over snake_case conversion', () => {
		const res = toFieldErrors(
			{
				outlet_id: ['wajib dipilih']
			},
			['outlet'],
			{ outlet_id: 'outlet' }
		);

		expect(res).toEqual({
			fields: {
				outlet: ['wajib dipilih']
			},
			unmatched: []
		});
	});

	test('matches path whose first segment is in knownKeys and puts unknown paths into unmatched', () => {
		const res = toFieldErrors(
			{
				'items.0.qty': ['wajib diisi'],
				'extra_data.note_1': ['terlalu panjang', 'harus huruf']
			},
			['items']
		);

		expect(res).toEqual({
			fields: {
				'items.0.qty': ['wajib diisi']
			},
			unmatched: [
				{
					key: 'extraData.note1',
					messages: ['terlalu panjang', 'harus huruf']
				}
			]
		});
	});
});
