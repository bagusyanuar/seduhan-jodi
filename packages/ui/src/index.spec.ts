import { describe, expect, it } from 'vitest';
import * as ui from './index';

describe('@seduhan/ui table exports', () => {
	it('re-exports the TanStack helpers apps need', () => {
		expect(typeof ui.renderComponent).toBe('function');
		expect(typeof ui.renderSnippet).toBe('function');
	});

	it('exports the table factories and the pinned feature set', () => {
		expect(typeof ui.createDataTable).toBe('function');
		expect(typeof ui.createDataTableColumnHelper).toBe('function');
		expect(ui.dataTableFeatures).toHaveProperty('rowPaginationFeature');
		expect(ui.dataTableFeatures).toHaveProperty('rowSortingFeature');
	});
});
