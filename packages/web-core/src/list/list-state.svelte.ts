const DEFAULT_PAGE_SIZES = [10, 20, 50, 100] as const;
const PAGE_SIZE_STORAGE_KEY = 'seduhan.list.page-size';

export interface ListUrlAdapter {
	/** Must be reactive. */
	read(): URL;
	replace(url: URL): void;
}

export type Updater<T> = T | ((old: T) => T);

export interface ListStateOptions<TSort extends string, TFilter extends string> {
	url: ListUrlAdapter;
	sortFields: readonly TSort[];
	defaultSort: { id: TSort; desc: boolean };
	/** One validator per filter; the key is also the query param. */
	filters: Record<TFilter, (value: string) => boolean>;
	/** Default [10, 20, 50, 100]. */
	pageSizes?: readonly number[];
	storage?: Pick<Storage, 'getItem' | 'setItem'>;
}

export interface ListState<TSort extends string, TFilter extends string> {
	readonly search: string;
	searchInput: string;
	setSearch: (this: void, value: string) => void;
	filter: (this: void, key: TFilter) => string;
	setFilter: (this: void, key: TFilter, value: string) => void;
	readonly sorting: { id: TSort; desc: boolean }[];
	setSorting: (this: void, updater: Updater<{ id: string; desc: boolean }[]>) => void;
	readonly pagination: { pageIndex: number; pageSize: number };
	setPagination: (this: void, updater: Updater<{ pageIndex: number; pageSize: number }>) => void;
	readonly hasActiveFilters: boolean;
	reset: (this: void) => void;
}

function readPositiveInt(raw: string | null): number | undefined {
	if (!raw || !/^[1-9]\d*$/.test(raw)) return undefined;
	const parsed = Number.parseInt(raw, 10);
	return Number.isSafeInteger(parsed) && parsed >= 1 ? parsed : undefined;
}

function readStoredPageSize(
	storage: Pick<Storage, 'getItem' | 'setItem'> | undefined,
	pageSizes: readonly number[]
): number {
	const fallback = pageSizes[0] ?? 10;
	if (!storage) return fallback;
	try {
		const raw = storage.getItem(PAGE_SIZE_STORAGE_KEY);
		const parsed = readPositiveInt(raw);
		if (parsed !== undefined && pageSizes.includes(parsed)) {
			return parsed;
		}
	} catch {
		// Storage may throw in restricted contexts; fall back to default.
	}
	return fallback;
}

function writeStoredPageSize(
	storage: Pick<Storage, 'getItem' | 'setItem'> | undefined,
	pageSize: number
): void {
	if (!storage) return;
	try {
		storage.setItem(PAGE_SIZE_STORAGE_KEY, String(pageSize));
	} catch {
		// Ignore storage write errors.
	}
}

function getDefaultStorage(): Pick<Storage, 'getItem' | 'setItem'> | undefined {
	try {
		return typeof localStorage !== 'undefined' ? localStorage : undefined;
	} catch {
		return undefined;
	}
}

function readSearchParam(url: URL): string {
	return url.searchParams.get('search')?.trim() ?? '';
}

export function createListState<TSort extends string, TFilter extends string>(
	options: ListStateOptions<TSort, TFilter>
): ListState<TSort, TFilter> {
	const pageSizes = options.pageSizes ?? DEFAULT_PAGE_SIZES;
	const storage = options.storage ?? getDefaultStorage();
	const sortFieldSet = new Set<string>(options.sortFields);
	const filterKeys = Object.keys(options.filters) as TFilter[];

	let pageSize = $state<number>(readStoredPageSize(storage, pageSizes));
	let draftSearch = $state<{ value: string; forUrlSearch: string } | null>(null);

	function readSort(url: URL): { id: TSort; desc: boolean } {
		const rawSort = url.searchParams.get('sort');
		const rawOrder = url.searchParams.get('order');
		const orderDesc =
			rawOrder === 'desc' ? true : rawOrder === 'asc' ? false : options.defaultSort.desc;

		if (rawSort === null || rawSort === '') {
			return { id: options.defaultSort.id, desc: orderDesc };
		}
		if (sortFieldSet.has(rawSort)) {
			return { id: rawSort as TSort, desc: orderDesc };
		}
		return { id: options.defaultSort.id, desc: options.defaultSort.desc };
	}

	function readPageIndex(url: URL): number {
		const page = readPositiveInt(url.searchParams.get('page'));
		return page !== undefined ? page - 1 : 0;
	}

	function readFilter(url: URL, key: TFilter): string {
		const raw = url.searchParams.get(key);
		if (raw === null || raw === '') return '';
		return options.filters[key](raw) ? raw : '';
	}

	function commitUrl(nextUrl: URL, currentUrl: URL): void {
		if (nextUrl.href !== currentUrl.href) {
			options.url.replace(nextUrl);
		}
	}

	return {
		get search(): string {
			return readSearchParam(options.url.read());
		},

		get searchInput(): string {
			const urlSearch = readSearchParam(options.url.read());
			if (draftSearch !== null && draftSearch.forUrlSearch === urlSearch) {
				return draftSearch.value;
			}
			return urlSearch;
		},

		set searchInput(value: string) {
			const urlSearch = readSearchParam(options.url.read());
			draftSearch = { value, forUrlSearch: urlSearch };
		},

		setSearch(value: string): void {
			const trimmed = value.trim();
			const currentUrl = options.url.read();
			const currentUrlSearch = readSearchParam(currentUrl);
			const nextUrl = new URL(currentUrl.href);

			if (trimmed === '') {
				nextUrl.searchParams.delete('search');
			} else {
				nextUrl.searchParams.set('search', trimmed);
			}
			if (trimmed !== currentUrlSearch) {
				nextUrl.searchParams.delete('page');
			}

			commitUrl(nextUrl, currentUrl);

			const updatedUrlSearch = readSearchParam(options.url.read());
			const anchor = updatedUrlSearch === trimmed ? trimmed : currentUrlSearch;
			if (draftSearch !== null && draftSearch.value.trim() === trimmed) {
				draftSearch = { value: draftSearch.value, forUrlSearch: anchor };
			} else {
				draftSearch =
					updatedUrlSearch === trimmed ? null : { value: trimmed, forUrlSearch: anchor };
			}
		},

		filter(key: TFilter): string {
			return readFilter(options.url.read(), key);
		},

		setFilter(key: TFilter, value: string): void {
			const currentUrl = options.url.read();
			const currentValue = readFilter(currentUrl, key);
			const nextValue = value !== '' && options.filters[key](value) ? value : '';
			if (nextValue === currentValue && (currentUrl.searchParams.get(key) ?? '') === nextValue) {
				return;
			}

			const nextUrl = new URL(currentUrl.href);
			if (nextValue !== '') {
				nextUrl.searchParams.set(key, nextValue);
			} else {
				nextUrl.searchParams.delete(key);
			}
			if (nextValue !== currentValue) {
				nextUrl.searchParams.delete('page');
			}

			commitUrl(nextUrl, currentUrl);
		},

		get sorting(): { id: TSort; desc: boolean }[] {
			return [readSort(options.url.read())];
		},

		setSorting(updater: Updater<{ id: string; desc: boolean }[]>): void {
			const currentUrl = options.url.read();
			const currentSort = readSort(currentUrl);
			const nextList = typeof updater === 'function' ? updater([currentSort]) : updater;
			const first = nextList[0];

			const nextSort: { id: TSort; desc: boolean } =
				first && sortFieldSet.has(first.id)
					? { id: first.id as TSort, desc: first.desc }
					: { id: options.defaultSort.id, desc: options.defaultSort.desc };

			if (nextSort.id === currentSort.id && nextSort.desc === currentSort.desc) {
				return;
			}

			const nextUrl = new URL(currentUrl.href);
			const isDefault =
				nextSort.id === options.defaultSort.id && nextSort.desc === options.defaultSort.desc;

			if (isDefault) {
				nextUrl.searchParams.delete('sort');
				nextUrl.searchParams.delete('order');
			} else {
				nextUrl.searchParams.set('sort', nextSort.id);
				nextUrl.searchParams.set('order', nextSort.desc ? 'desc' : 'asc');
			}
			nextUrl.searchParams.delete('page');

			commitUrl(nextUrl, currentUrl);
		},

		get pagination(): { pageIndex: number; pageSize: number } {
			return {
				pageIndex: readPageIndex(options.url.read()),
				pageSize
			};
		},

		setPagination(updater: Updater<{ pageIndex: number; pageSize: number }>): void {
			const currentUrl = options.url.read();
			const currentPagination = {
				pageIndex: readPageIndex(currentUrl),
				pageSize
			};
			const nextPagination = typeof updater === 'function' ? updater(currentPagination) : updater;

			const nextUrl = new URL(currentUrl.href);

			if (nextPagination.pageSize !== pageSize && pageSizes.includes(nextPagination.pageSize)) {
				pageSize = nextPagination.pageSize;
				writeStoredPageSize(storage, nextPagination.pageSize);
				nextUrl.searchParams.delete('page');
			} else {
				const safeIndex = Math.max(0, Math.floor(nextPagination.pageIndex));
				if (safeIndex === 0) {
					nextUrl.searchParams.delete('page');
				} else {
					nextUrl.searchParams.set('page', String(safeIndex + 1));
				}
			}

			commitUrl(nextUrl, currentUrl);
		},

		get hasActiveFilters(): boolean {
			const url = options.url.read();
			if (readSearchParam(url) !== '') return true;
			return filterKeys.some((key) => readFilter(url, key) !== '');
		},

		reset(): void {
			draftSearch = null;
			const currentUrl = options.url.read();
			const nextUrl = new URL(currentUrl.href);
			nextUrl.searchParams.delete('search');
			for (const key of filterKeys) {
				nextUrl.searchParams.delete(key);
			}
			nextUrl.searchParams.delete('page');
			commitUrl(nextUrl, currentUrl);
		}
	};
}

export function listViewState(query: {
	isError: boolean;
	isPending: boolean;
	isPlaceholderData: boolean;
	itemCount: number;
}): { isLoading: boolean; isEmpty: boolean } {
	return {
		isLoading: query.isPending || (query.isPlaceholderData && query.itemCount === 0),
		isEmpty: !query.isError && !query.isPending && !query.isPlaceholderData && query.itemCount === 0
	};
}
