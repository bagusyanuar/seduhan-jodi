import { describe, expect, it } from 'vitest';
import { buildPageRange } from './data-table.pagination';

describe('buildPageRange', () => {
	it('returns nothing when there are no pages', () => {
		expect(buildPageRange(1, 0)).toEqual([]);
	});

	it('shows a single page', () => {
		expect(buildPageRange(1, 1)).toEqual([1]);
	});

	it('shows every page when they all fit', () => {
		expect(buildPageRange(1, 5)).toEqual([1, 2, 3, 4, 5]);
		expect(buildPageRange(4, 7)).toEqual([1, 2, 3, 4, 5, 6, 7]);
	});

	it('puts an ellipsis on both sides of a page in the middle', () => {
		expect(buildPageRange(6, 20)).toEqual([1, 'ellipsis', 5, 6, 7, 'ellipsis', 20]);
	});

	it('keeps the same number of slots at the first and the last page', () => {
		expect(buildPageRange(1, 20)).toEqual([1, 2, 3, 4, 5, 'ellipsis', 20]);
		expect(buildPageRange(20, 20)).toEqual([1, 'ellipsis', 16, 17, 18, 19, 20]);
	});

	it('shows a page instead of an ellipsis that would hide only that page', () => {
		expect(buildPageRange(4, 20)).toEqual([1, 2, 3, 4, 5, 'ellipsis', 20]);
		expect(buildPageRange(5, 20)).toEqual([1, 'ellipsis', 4, 5, 6, 'ellipsis', 20]);
	});

	it('clamps a current page outside the range', () => {
		expect(buildPageRange(0, 20)).toEqual(buildPageRange(1, 20));
		expect(buildPageRange(99, 20)).toEqual(buildPageRange(20, 20));
	});

	it('takes sibling and boundary counts', () => {
		expect(buildPageRange(10, 20, { siblingCount: 2, boundaryCount: 2 })).toEqual([
			1,
			2,
			'ellipsis',
			8,
			9,
			10,
			11,
			12,
			'ellipsis',
			19,
			20
		]);
		expect(buildPageRange(10, 20, { siblingCount: 0, boundaryCount: 0 })).toEqual([
			'ellipsis',
			10,
			'ellipsis'
		]);
	});
});
