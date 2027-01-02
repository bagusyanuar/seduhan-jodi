import { createDataTable } from '@seduhan/ui';
import { createListState, listViewState, type ListUrlAdapter } from '@seduhan/web-core';
import { createQuery, keepPreviousData } from '@tanstack/svelte-query';
import { createSvelteKitListUrl } from '$lib/shared/infrastructure/list-url.svelte';
import type { User, UserStatus } from '../../domain/user.entity';
import type { UserListFilters, UserListParams, UserSortField } from '../../domain/user.repository';
import { userUseCases, type UserUseCases } from '../../application/user.use-cases';
import { userColumns } from '../components/user-table/user-table.columns';
import { userKeys } from './user.query-keys';

const SORT_FIELDS: readonly UserSortField[] = ['name', 'username', 'created_at', 'last_login_at'];
const UUID_PATTERN = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

function isUserStatus(value: string): value is UserStatus {
	return value === 'active' || value === 'inactive';
}

function isUuid(value: string): boolean {
	return UUID_PATTERN.test(value);
}

export function useUserPage(
	getUseCases: () => UserUseCases = () => userUseCases,
	getListUrl: () => ListUrlAdapter | undefined = () => undefined
) {
	const fallbackListUrl = createSvelteKitListUrl();
	const listUrl: ListUrlAdapter = {
		read: () => (getListUrl() ?? fallbackListUrl).read(),
		replace: (url) => (getListUrl() ?? fallbackListUrl).replace(url)
	};

	const list = createListState<UserSortField, 'status' | 'role'>({
		url: listUrl,
		sortFields: SORT_FIELDS,
		defaultSort: { id: 'name', desc: false },
		filters: {
			status: isUserStatus,
			role: isUuid
		}
	});

	const listParams = $derived<UserListParams>({
		page: list.pagination.pageIndex + 1,
		perPage: list.pagination.pageSize,
		search: list.search || undefined,
		sortBy: list.sorting[0]?.id ?? 'name',
		sortOrder: list.sorting[0]?.desc ? 'desc' : 'asc'
	});

	const statusFilter = $derived(list.filter('status') as UserStatus | '');
	const roleFilter = $derived(list.filter('role'));

	const filters = $derived<UserListFilters>({
		status: statusFilter === '' ? undefined : statusFilter,
		roleId: roleFilter === '' ? undefined : roleFilter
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
				return list.sorting;
			},
			get pagination() {
				return list.pagination;
			}
		},
		onSortingChange: list.setSorting,
		onPaginationChange: list.setPagination
	});

	const viewState = $derived(
		listViewState({
			isError: query.isError,
			isPending: query.isPending,
			isPlaceholderData: query.isPlaceholderData,
			itemCount: query.data?.items.length ?? 0
		})
	);

	return {
		get searchInput() {
			return list.searchInput;
		},
		set searchInput(value: string) {
			list.searchInput = value;
		},
		get statusFilter() {
			return statusFilter;
		},
		set statusFilter(value: UserStatus | '') {
			list.setFilter('status', value);
		},
		get roleFilter() {
			return roleFilter;
		},
		set roleFilter(value: string) {
			list.setFilter('role', value);
		},
		setDebouncedSearch: list.setSearch,
		resetFilters: list.reset,
		get isEmpty() {
			return viewState.isEmpty;
		},
		get isInitialOrEmptyPlaceholder() {
			return viewState.isLoading;
		},
		get hasActiveFilters() {
			return list.hasActiveFilters;
		},
		query,
		table
	};
}
