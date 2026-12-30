import { cva, type VariantProps } from 'class-variance-authority';

/** The scroll container and its hairline border; the table itself has no fill of its own. */
export const TABLE_CONTAINER =
	'border-line bg-surface relative w-full overflow-auto rounded-lg border';

export const TABLE = 'w-full border-collapse text-left text-sm';

export const tableHeaderVariants = cva('', {
	variants: {
		sticky: { true: 'sticky top-0 z-10', false: '' }
	},
	defaultVariants: { sticky: false }
});

export const TABLE_ROW = 'border-line-subtle border-b transition-colors last:border-b-0';

/**
 * Shared by header and body cells. `numeric` wins over `align`: money and quantities are always
 * right-aligned with tabular figures (design-system.md section 5).
 */
const alignment = {
	align: { left: 'text-left', right: 'text-right' },
	numeric: { true: 'text-right tabular-nums', false: '' }
} as const;

export const tableHeadVariants = cva(
	'bg-surface-subtle border-line text-ink-muted px-compact h-10 border-b align-middle font-medium whitespace-nowrap',
	{ variants: alignment, defaultVariants: { align: 'left', numeric: false } }
);

export const tableCellVariants = cva('text-ink px-compact py-control-y h-11 align-middle', {
	variants: alignment,
	defaultVariants: { align: 'left', numeric: false }
});

export type TableAlign = NonNullable<VariantProps<typeof tableCellVariants>['align']>;
