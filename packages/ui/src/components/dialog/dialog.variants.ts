import { cva, type VariantProps } from 'class-variance-authority';
import { FLOATING_SURFACE } from '../../utils/floating';

/** Dialog panel of docs/architecture/web-foundation.md section 6.3, centered over the overlay. */
export const dialogVariants = cva(
	[
		FLOATING_SURFACE,
		'p-surface gap-loose fixed top-1/2 left-1/2 z-50 flex max-h-[calc(100vh-2rem)] w-[calc(100vw-2rem)] -translate-x-1/2 -translate-y-1/2 flex-col overflow-y-auto outline-none'
	],
	{
		variants: {
			size: {
				sm: 'max-w-sm',
				md: 'max-w-lg',
				lg: 'max-w-2xl'
			}
		},
		defaultVariants: { size: 'md' }
	}
);

export type DialogVariantProps = VariantProps<typeof dialogVariants>;
export type DialogSize = NonNullable<DialogVariantProps['size']>;
