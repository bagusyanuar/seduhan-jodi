import { describe, expect, it } from 'vitest';
import { buttonVariants } from './button.variants';

describe('buttonVariants', () => {
	it.each([
		['primary', ['bg-brand-solid', 'text-brand-fg', 'not-disabled:hover:bg-brand-solid-hover']],
		['secondary', ['border', 'border-line', 'bg-transparent']],
		['ghost', ['bg-transparent', 'not-disabled:hover:bg-surface-muted']],
		['danger', ['bg-danger-solid', 'text-danger-fg']]
	] as const)('%s uses its token classes', (variant, expected) => {
		const classes = buttonVariants({ variant }).split(' ');
		for (const name of expected) expect(classes).toContain(name);
	});

	it.each([
		['md', 'h-9'],
		['sm', 'h-8'],
		['icon', 'size-9']
	] as const)('size %s sets %s', (size, expected) => {
		expect(buttonVariants({ size }).split(' ')).toContain(expected);
	});

	it('defaults to secondary and md', () => {
		expect(buttonVariants()).toBe(buttonVariants({ variant: 'secondary', size: 'md' }));
	});

	it('carries the focus ring and the disabled look, and no dark: pair', () => {
		const classes = buttonVariants({ variant: 'primary' });
		expect(classes).toContain('focus-visible:ring-2');
		expect(classes).toContain('focus-visible:ring-focus-ring');
		expect(classes).toContain('disabled:opacity-50');
		expect(classes).toContain('disabled:cursor-not-allowed');
		expect(classes.split(' ').some((name) => name.startsWith('dark:'))).toBe(false);
	});
});
