import { describe, expect, it } from 'vitest';
import { cn } from './cn';

describe('cn', () => {
	it.each([
		[['p-surface', 'p-4'], 'p-4'],
		[['px-control-x', 'px-2'], 'px-2'],
		[['gap-tight', 'gap-2'], 'gap-2'],
		[['text-sm', 'text-ink'], 'text-sm text-ink'],
		[['bg-canvas', 'bg-surface'], 'bg-surface']
	])('merges %j into "%s"', (inputs, expected) => {
		expect(cn(...inputs)).toBe(expected);
	});

	it('drops falsy values', () => {
		expect(cn('p-compact', false, undefined, { 'text-ink': true, 'text-ink-muted': false })).toBe(
			'p-compact text-ink'
		);
	});
});
