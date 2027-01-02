import type { SelectItem } from '@seduhan/ui';
import type { PaginatedResult, Result } from '@seduhan/web-core';
import { createInfiniteQuery } from '@tanstack/svelte-query';

const DEFAULT_PER_PAGE = 20;
const DEFAULT_DEBOUNCE_MS = 300;
const MAX_SEARCH_LENGTH = 100;

export type CreateLookupOptions<T> = {
	queryKey: () => readonly unknown[];
	fetchPage: (params: {
		search: string;
		page: number;
		perPage: number;
	}) => Promise<Result<PaginatedResult<T>>>;
	toItem: (row: T) => SelectItem;
	selected?: () => SelectItem | undefined;
	perPage?: number;
	debounceMs?: number;
};

export type LookupState = {
	search: string;
	readonly items: SelectItem[];
	readonly isLoading: boolean;
	readonly hasMore: boolean;
	readonly isLoadingMore: boolean;
	readonly errorMessage: string | undefined;
	loadMore: () => void;
	retry: () => void;
	setOpen: (open: boolean) => void;
};

/**
 * Connects a `Combobox` (`serverSearch`) to a paginated `/lookup` endpoint with debounced search
 * and infinite scroll. Must be called during component initialization.
 */
export function createLookup<T>(options: CreateLookupOptions<T>): LookupState {
	const perPage = options.perPage ?? DEFAULT_PER_PAGE;
	const debounceMs = options.debounceMs ?? DEFAULT_DEBOUNCE_MS;

	let opened = $state(false);
	let searchInput = $state('');
	let debouncedSearch = $state('');
	let debounceTimer: ReturnType<typeof setTimeout> | undefined;

	$effect(() => () => clearTimeout(debounceTimer));

	const query = createInfiniteQuery(() => {
		const search = debouncedSearch;
		return {
			queryKey: [...options.queryKey(), search],
			queryFn: async ({ pageParam }) => {
				const result = await options.fetchPage({
					search,
					page: pageParam,
					perPage
				});
				if (!result.success) throw result.error;
				return result.data;
			},
			initialPageParam: 1,
			getNextPageParam: (lastPage) =>
				lastPage.meta.page < lastPage.meta.totalPages ? lastPage.meta.page + 1 : undefined,
			enabled: opened
		};
	});

	const items = $derived.by(() => {
		const pages = query.data?.pages ?? [];
		const seen: Record<string, true> = {};
		const list: SelectItem[] = [];
		for (const page of pages) {
			for (const row of page.items) {
				const item = options.toItem(row);
				if (!Object.hasOwn(seen, item.value)) {
					seen[item.value] = true;
					list.push(item);
				}
			}
		}
		const currentSelected = options.selected?.();
		if (currentSelected && debouncedSearch === '' && !Object.hasOwn(seen, currentSelected.value)) {
			list.unshift(currentSelected);
		}
		return list;
	});

	const isLoading = $derived(opened && query.isPending && !query.isFetchingNextPage);
	const hasMore = $derived(Boolean(query.hasNextPage));
	const isLoadingMore = $derived(query.isFetchingNextPage);
	const hasError = $derived(query.isError || query.isFetchNextPageError);
	const errorMessage = $derived(
		hasError && !query.isFetching
			? query.error instanceof Error
				? query.error.message
				: 'Terjadi kesalahan'
			: undefined
	);

	function loadMore(): void {
		if (!opened || !query.hasNextPage || query.isFetchingNextPage || hasError) return;
		void query.fetchNextPage();
	}

	function retry(): void {
		if (query.isFetchNextPageError) {
			void query.fetchNextPage();
			return;
		}
		void query.refetch();
	}

	function setOpen(open: boolean): void {
		if (open) opened = true;
	}

	return {
		get search() {
			return searchInput;
		},
		set search(next: string) {
			const clamped = next.slice(0, MAX_SEARCH_LENGTH);
			searchInput = clamped;
			clearTimeout(debounceTimer);
			if (clamped === '') {
				debouncedSearch = '';
				return;
			}
			debounceTimer = setTimeout(() => {
				debouncedSearch = clamped;
			}, debounceMs);
		},
		get items() {
			return items;
		},
		get isLoading() {
			return isLoading;
		},
		get hasMore() {
			return hasMore;
		},
		get isLoadingMore() {
			return isLoadingMore;
		},
		get errorMessage() {
			return errorMessage;
		},
		loadMore,
		retry,
		setOpen
	};
}
