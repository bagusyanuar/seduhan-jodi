import { createDataTable, type PaginationState, type SortingState } from '@seduhan/ui';
import { createQuery, keepPreviousData } from '@tanstack/svelte-query';
import type { User, UserStatus } from '../../domain/user.entity';
import type { UserListFilters, UserListParams, UserSortField } from '../../domain/user.repository';
import { userUseCases, type UserUseCases } from '../../application/user.use-cases';
import { userColumns } from '../components/user-table/user-table.columns';
import { userKeys } from './user.query-keys';

const VALID_SORT_FIELDS = new Set<UserSortField>([
	'name',
	'username',
	'created_at',
	'last_login_at'
]);

function toSortField(id: string | undefined): UserSortField {
	if (id && VALID_SORT_FIELDS.has(id as UserSortField)) {
		return id as UserSortField;
	}
	return 'name';
}

export function useUserPage(getUseCases: () => UserUseCases = () => userUseCases) {
	let searchInput = $state('');
	let debouncedSearch = $state('');
	let statusFilter = $state<UserStatus | ''>('');
	let sorting = $state<SortingState>([{ id: 'name', desc: false }]);
	let pagination = $state<PaginationState>({ pageIndex: 0, pageSize: 10 });

	const listParams = $derived<UserListParams>({
		page: pagination.pageIndex + 1,
		perPage: pagination.pageSize,
		search: debouncedSearch || undefined,
		sortBy: toSortField(sorting[0]?.id),
		sortOrder: sorting[0]?.desc ? 'desc' : 'asc'
	});

	const filters = $derived<UserListFilters>({
		status: statusFilter === '' ? undefined : statusFilter
	});

	const query = createQuery(() => ({
		queryKey: userKeys.list(listParams, filters),
		queryFn: async () => {
			const result = await getUseCases().listUsers(listParams, filters);
			if (!result.success) throw result.error;
			return result.data;
		},
		placeholderData: keepPreviousData
	}));

	const table = createDataTable<User>({
		columns: userColumns,
		get data() {
			return query.data?.items ?? [];
		},
		get rowCount() {
			return query.data?.meta.totalData;
		},
		manualSorting: true,
		manualPagination: true,
		state: {
			get sorting() {
				return sorting;
			},
			get pagination() {
				return pagination;
			}
		},
		onSortingChange: (updater) => {
			sorting = typeof updater === 'function' ? updater(sorting) : updater;
			pagination = { ...pagination, pageIndex: 0 };
		},
		onPaginationChange: (updater) => {
			pagination = typeof updater === 'function' ? updater(pagination) : updater;
		}
	});

	const isEmpty = $derived(
		!query.isError &&
			!query.isPending &&
			!query.isPlaceholderData &&
			(query.data?.items.length ?? 0) === 0
	);
	const isInitialOrEmptyPlaceholder = $derived(
		query.isPending || (query.isPlaceholderData && (query.data?.items.length ?? 0) === 0)
	);
	const hasActiveFilters = $derived(debouncedSearch !== '' || statusFilter !== '');

	function setDebouncedSearch(value: string): void {
		const trimmed = value.trim();
		if (trimmed === debouncedSearch) return;
		debouncedSearch = trimmed;
		pagination = { ...pagination, pageIndex: 0 };
	}

	function resetFilters(): void {
		searchInput = '';
		debouncedSearch = '';
		statusFilter = '';
		pagination = { ...pagination, pageIndex: 0 };
	}

	return {
		get searchInput() {
			return searchInput;
		},
		set searchInput(value: string) {
			searchInput = value;
		},
		get statusFilter() {
			return statusFilter;
		},
		set statusFilter(value: UserStatus | '') {
			if (value === statusFilter) return;
			statusFilter = value;
			pagination = { ...pagination, pageIndex: 0 };
		},
		setDebouncedSearch,
		resetFilters,
		get isEmpty() {
			return isEmpty;
		},
		get isInitialOrEmptyPlaceholder() {
			return isInitialOrEmptyPlaceholder;
		},
		get hasActiveFilters() {
			return hasActiveFilters;
		},
		query,
		table
	};
}
