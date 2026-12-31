import { describe, expect, it } from 'vitest';
import { mapPaginationMeta, toListQuery } from './list';

describe('toListQuery', () => {
	it('maps camelCase params to snake_case and drops empty or undefined values', () => {
		expect(
			toListQuery(
				{
					page: 2,
					perPage: 25,
					search: 'budi',
					sortBy: 'created_at',
					sortOrder: 'desc'
				},
				{
					status: 'active',
					empty: '',
					omitted: undefined
				}
			)
		).toEqual({
			page: 2,
			per_page: 25,
			search: 'budi',
			sort_by: 'created_at',
			sort_order: 'desc',
			status: 'active'
		});
	});

	it('drops empty search and sortBy', () => {
		expect(toListQuery({ page: 1, perPage: 10, search: '', sortBy: '' })).toEqual({
			page: 1,
			per_page: 10
		});
	});
});

describe('mapPaginationMeta', () => {
	it('maps snake_case PaginationMetaDto to camelCase PaginationMeta', () => {
		expect(
			mapPaginationMeta({
				page: 1,
				per_page: 20,
				total_data: 45,
				total_pages: 3
			})
		).toEqual({
			page: 1,
			perPage: 20,
			totalData: 45,
			totalPages: 3
		});
	});
});
