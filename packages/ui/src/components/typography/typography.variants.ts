import { cva, type VariantProps } from 'class-variance-authority';

/** The restrained type scale of svelte-tailwind.md section 4: nothing below text-sm, no bold. */
export const typographyVariants = cva('', {
	variants: {
		variant: {
			title: 'text-ink text-2xl font-semibold tracking-tight',
			heading: 'text-ink text-xl font-semibold tracking-tight',
			subheading: 'text-ink text-lg font-medium',
			body: 'text-ink text-sm',
			muted: 'text-ink-muted text-sm',
			label: 'text-ink text-sm font-medium'
		}
	}
});

export type TypographyVariant = NonNullable<VariantProps<typeof typographyVariants>['variant']>;

/** Element used when `as` is not given. */
export const DEFAULT_ELEMENT: Record<TypographyVariant, 'h1' | 'h2' | 'h3' | 'p' | 'span'> = {
	title: 'h1',
	heading: 'h2',
	subheading: 'h3',
	body: 'p',
	muted: 'p',
	label: 'span'
};
