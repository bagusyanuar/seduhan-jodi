export type PageRangeItem = number | 'ellipsis';

export interface PageRangeOptions {
	/** Pages shown on each side of the current page. Default 1. */
	siblingCount?: number;
	/** Pages always shown at the start and at the end. Default 1. */
	boundaryCount?: number;
}

function range(start: number, end: number): number[] {
	return end < start ? [] : Array.from({ length: end - start + 1 }, (_, i) => start + i);
}

/**
 * Page buttons for a paginator, 1-based, with `'ellipsis'` where pages are left out. The number of
 * slots stays the same while the current page moves, so the buttons do not jump under the pointer:
 * an ellipsis that would hide a single page shows that page instead.
 */
export function buildPageRange(
	current: number,
	total: number,
	options: PageRangeOptions = {}
): PageRangeItem[] {
	const siblingCount = Math.max(0, options.siblingCount ?? 1);
	const boundaryCount = Math.max(0, options.boundaryCount ?? 1);
	if (total <= 0) return [];
	const page = Math.min(Math.max(current, 1), total);

	const startPages = range(1, Math.min(boundaryCount, total));
	const endPages = range(Math.max(total - boundaryCount + 1, boundaryCount + 1), total);

	const siblingsStart = Math.max(
		Math.min(page - siblingCount, total - boundaryCount - siblingCount * 2 - 1),
		boundaryCount + 2
	);
	const firstEndPage = endPages[0];
	const siblingsEnd = Math.min(
		Math.max(page + siblingCount, boundaryCount + siblingCount * 2 + 2),
		firstEndPage === undefined ? total - 1 : firstEndPage - 2
	);

	const beforeSiblings: PageRangeItem[] =
		siblingsStart > boundaryCount + 2
			? ['ellipsis']
			: boundaryCount + 1 < total - boundaryCount
				? [boundaryCount + 1]
				: [];
	const afterSiblings: PageRangeItem[] =
		siblingsEnd < total - boundaryCount - 1
			? ['ellipsis']
			: total - boundaryCount > boundaryCount
				? [total - boundaryCount]
				: [];

	return [
		...startPages,
		...beforeSiblings,
		...range(siblingsStart, siblingsEnd),
		...afterSiblings,
		...endPages
	];
}
