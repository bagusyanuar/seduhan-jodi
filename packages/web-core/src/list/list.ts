import type { PaginationMetaDto } from '../api/envelope.dto';

export interface ListParams<TSort extends string = string> {
	page: number;
	perPage: number;
	search?: string;
	sortBy?: TSort;
	sortOrder?: 'asc' | 'desc';
}

export interface PaginationMeta {
	page: number;
	perPage: number;
	totalData: number;
	totalPages: number;
}

export interface PaginatedResult<T> {
	items: T[];
	meta: PaginationMeta;
}

export function toListQuery(
	params: ListParams,
	filters?: Record<string, string | undefined>
): Record<string, string | number> {
	const query: Record<string, string | number> = {
		page: params.page,
		per_page: params.perPage
	};

	if (params.search !== undefined && params.search !== '') {
		query.search = params.search;
	}
	if (params.sortBy !== undefined && params.sortBy !== '') {
		query.sort_by = params.sortBy;
	}
	if (params.sortOrder !== undefined) {
		query.sort_order = params.sortOrder;
	}

	if (filters) {
		for (const [key, value] of Object.entries(filters)) {
			if (value !== undefined && value !== '') {
				query[key] = value;
			}
		}
	}

	return query;
}

export function mapPaginationMeta(dto: PaginationMetaDto): PaginationMeta {
	return {
		page: dto.page,
		perPage: dto.per_page,
		totalData: dto.total_data,
		totalPages: dto.total_pages
	};
}
