import { describe, expect, it } from 'vitest';
import { filterComboboxItems } from './combobox.filter';

const items = [
	{ value: '1', label: 'Kopi Arabika' },
	{ value: '2', label: 'Kopi Robusta' },
	{ value: '3', label: 'Gula Aren' }
];

describe('filterComboboxItems', () => {
	it('returns every item for an empty or blank query', () => {
		expect(filterComboboxItems(items, '')).toEqual(items);
		expect(filterComboboxItems(items, '   ')).toEqual(items);
	});

	it('matches a case-insensitive substring of the label', () => {
		expect(filterComboboxItems(items, 'KOPI').map((item) => item.value)).toEqual(['1', '2']);
		expect(filterComboboxItems(items, 'bust').map((item) => item.value)).toEqual(['2']);
	});

	it('ignores surrounding spaces and returns nothing when no label matches', () => {
		expect(filterComboboxItems(items, ' aren ').map((item) => item.value)).toEqual(['3']);
		expect(filterComboboxItems(items, 'teh')).toEqual([]);
	});

	it('does not match on the value', () => {
		expect(filterComboboxItems(items, '1')).toEqual([]);
	});
});
