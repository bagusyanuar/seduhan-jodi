import { describe, expect, it } from 'vitest';
import { createFakeListUrl } from '../testing';
import { createListState, listViewState } from './list-state.svelte';

type SortField = 'name' | 'username' | 'created_at';
type FilterKey = 'status';

function createMemoryStorage(initial: Record<string, string> = {}) {
	const map = new Map(Object.entries(initial));
	return {
		getItem: (key: string) => map.get(key) ?? null,
		setItem: (key: string, value: string) => {
			map.set(key, value);
		}
	};
}

function makeState(
	initialUrl = 'http://localhost/users',
	storage: Pick<Storage, 'getItem' | 'setItem'> = createMemoryStorage()
) {
	const url = createFakeListUrl(initialUrl);
	const state = createListState<SortField, FilterKey>({
		url,
		sortFields: ['name', 'username', 'created_at'],
		defaultSort: { id: 'name', desc: false },
		filters: {
			status: (value) => value === 'active' || value === 'inactive'
		},
		storage
	});
	return { url, state };
}

describe('createListState', () => {
	describe('read and validation', () => {
		it('restores search, filter, sort, order, and page from the URL', () => {
			const { state } = makeState(
				'http://localhost/users?search=adi&status=active&sort=username&order=desc&page=3'
			);

			expect(state.search).toBe('adi');
			expect(state.searchInput).toBe('adi');
			expect(state.filter('status')).toBe('active');
			expect(state.sorting).toEqual([{ id: 'username', desc: true }]);
			expect(state.pagination).toEqual({ pageIndex: 2, pageSize: 10 });
			expect(state.hasActiveFilters).toBe(true);
		});

		it('falls back to defaults for invalid URL params', () => {
			const { state } = makeState(
				'http://localhost/users?page=abc&sort=password&order=sideways&status=deleted'
			);

			expect(state.search).toBe('');
			expect(state.filter('status')).toBe('');
			expect(state.sorting).toEqual([{ id: 'name', desc: false }]);
			expect(state.pagination).toEqual({ pageIndex: 0, pageSize: 10 });
			expect(state.hasActiveFilters).toBe(false);
		});

		it('falls back to page 1 for non-positive or partially numeric page values', () => {
			for (const bad of ['0', '-2', '1abc', '1.5', '']) {
				const { state } = makeState(`http://localhost/users?page=${bad}`);
				expect(state.pagination.pageIndex).toBe(0);
			}
		});
	});

	describe('write, defaults, and page reset', () => {
		it('omits defaults from the URL and keeps unknown params', () => {
			const { url, state } = makeState('http://localhost/users?tab=all&page=2');

			state.setPagination({ pageIndex: 0, pageSize: 10 });
			expect(url.read().search).toBe('?tab=all');
			expect(url.replaceCount).toBe(1);

			state.setSorting([{ id: 'username', desc: true }]);
			expect(url.read().searchParams.get('sort')).toBe('username');
			expect(url.read().searchParams.get('order')).toBe('desc');
			expect(url.read().searchParams.get('tab')).toBe('all');

			// Setting back to defaultSort omits both sort and order
			state.setSorting([{ id: 'name', desc: false }]);
			expect(url.read().search).toBe('?tab=all');

			// Empty sorting array means default sort
			state.setSorting([{ id: 'created_at', desc: false }]);
			state.setSorting([]);
			expect(url.read().search).toBe('?tab=all');
		});

		it('trims search, resets to page 1, and makes one replace per change', () => {
			const { url, state } = makeState('http://localhost/users?page=4&tab=all');

			state.setSearch('  budi  ');
			expect(state.search).toBe('budi');
			expect(url.read().search).toBe('?tab=all&search=budi');
			expect(url.replaceCount).toBe(1);

			state.setSearch('   ');
			expect(state.search).toBe('');
			expect(url.read().search).toBe('?tab=all');
			expect(url.replaceCount).toBe(2);
		});

		it('resets to page 1 when filter, sort, or page size changes', () => {
			const { url, state } = makeState('http://localhost/users?page=3');

			state.setFilter('status', 'active');
			expect(state.pagination.pageIndex).toBe(0);
			expect(url.read().search).toBe('?status=active');
			expect(url.replaceCount).toBe(1);

			state.setPagination((old) => ({ ...old, pageIndex: 2 }));
			expect(state.pagination.pageIndex).toBe(2);
			expect(url.read().searchParams.get('page')).toBe('3');
			expect(url.replaceCount).toBe(2);

			state.setSorting([{ id: 'username', desc: false }]);
			expect(state.pagination.pageIndex).toBe(0);
			expect(url.read().searchParams.get('page')).toBeNull();
			expect(url.replaceCount).toBe(3);

			state.setPagination((old) => ({ ...old, pageIndex: 1 }));
			expect(state.pagination.pageIndex).toBe(1);
			expect(url.replaceCount).toBe(4);

			state.setPagination({ pageIndex: 1, pageSize: 50 });
			expect(state.pagination).toEqual({ pageIndex: 0, pageSize: 50 });
			expect(url.read().searchParams.get('page')).toBeNull();
			expect(url.replaceCount).toBe(5);
		});

		it('resets search and filters to page 1 while keeping sort and unknown params', () => {
			const { url, state } = makeState(
				'http://localhost/users?tab=all&search=adi&status=active&sort=username&order=desc&page=3'
			);

			state.reset();
			expect(state.search).toBe('');
			expect(state.searchInput).toBe('');
			expect(state.filter('status')).toBe('');
			expect(state.sorting).toEqual([{ id: 'username', desc: true }]);
			expect(state.pagination.pageIndex).toBe(0);
			expect(url.read().search).toBe('?tab=all&sort=username&order=desc');
		});
	});

	describe('searchInput reactivity', () => {
		it('follows external URL changes such as sidebar click or browser back', () => {
			const { url, state } = makeState('http://localhost/users?search=adi&status=active');

			state.searchInput = 'adib';
			expect(state.searchInput).toBe('adib');
			expect(state.search).toBe('adi');

			// External navigation (e.g. sidebar link)
			url.set('http://localhost/users');
			expect(state.searchInput).toBe('');
			expect(state.search).toBe('');
			expect(state.filter('status')).toBe('');

			// Browser back restores previous URL
			url.set('http://localhost/users?search=budi');
			expect(state.searchInput).toBe('budi');
			expect(state.search).toBe('budi');
		});

		it('preserves trailing space in searchInput after debounced commit while typing two words', () => {
			const { url, state } = makeState('http://localhost/users');

			state.searchInput = 'adi ';
			state.setSearch('adi');

			expect(state.search).toBe('adi');
			expect(state.searchInput).toBe('adi ');

			// External navigation still resets searchInput
			url.set('http://localhost/users');
			expect(state.searchInput).toBe('');
		});
	});

	describe('storage', () => {
		it('restores a valid page size and persists changes', () => {
			const storage = createMemoryStorage({ 'seduhan.list.page-size': '20' });
			const { state } = makeState('http://localhost/users', storage);

			expect(state.pagination.pageSize).toBe(20);

			state.setPagination({ pageIndex: 0, pageSize: 50 });
			expect(storage.getItem('seduhan.list.page-size')).toBe('50');
		});

		it('ignores unlisted page sizes from storage', () => {
			const storage = createMemoryStorage({ 'seduhan.list.page-size': '999' });
			const { state } = makeState('http://localhost/users', storage);

			expect(state.pagination.pageSize).toBe(10);
		});

		it('does not throw when storage throws on getItem or setItem', () => {
			const throwingStorage: Pick<Storage, 'getItem' | 'setItem'> = {
				getItem: () => {
					throw new Error('SecurityError');
				},
				setItem: () => {
					throw new Error('QuotaExceededError');
				}
			};
			const { state } = makeState('http://localhost/users', throwingStorage);

			expect(state.pagination.pageSize).toBe(10);
			state.setPagination({ pageIndex: 0, pageSize: 20 });
			expect(state.pagination.pageSize).toBe(20);
		});

		it('does not throw when accessing global localStorage throws SecurityError', () => {
			const originalDescriptor = Object.getOwnPropertyDescriptor(globalThis, 'localStorage');
			Object.defineProperty(globalThis, 'localStorage', {
				configurable: true,
				get() {
					throw new Error('SecurityError');
				}
			});
			try {
				const url = createFakeListUrl('http://localhost/users');
				const state = createListState<SortField, FilterKey>({
					url,
					sortFields: ['name', 'username', 'created_at'],
					defaultSort: { id: 'name', desc: false },
					filters: { status: (value) => value === 'active' || value === 'inactive' }
				});
				expect(state.pagination.pageSize).toBe(10);
			} finally {
				if (originalDescriptor) {
					Object.defineProperty(globalThis, 'localStorage', originalDescriptor);
				} else {
					Reflect.deleteProperty(globalThis, 'localStorage');
				}
			}
		});
	});
});

describe('listViewState', () => {
	it('computes isLoading and isEmpty for each query state', () => {
		expect(
			listViewState({ isError: false, isPending: true, isPlaceholderData: false, itemCount: 0 })
		).toEqual({ isLoading: true, isEmpty: false });

		expect(
			listViewState({ isError: false, isPending: false, isPlaceholderData: true, itemCount: 0 })
		).toEqual({ isLoading: true, isEmpty: false });

		expect(
			listViewState({ isError: false, isPending: false, isPlaceholderData: true, itemCount: 5 })
		).toEqual({ isLoading: false, isEmpty: false });

		expect(
			listViewState({ isError: false, isPending: false, isPlaceholderData: false, itemCount: 0 })
		).toEqual({ isLoading: false, isEmpty: true });

		expect(
			listViewState({ isError: true, isPending: false, isPlaceholderData: false, itemCount: 0 })
		).toEqual({ isLoading: false, isEmpty: false });
	});
});
