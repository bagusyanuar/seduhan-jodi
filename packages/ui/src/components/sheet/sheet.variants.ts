import { cva, type VariantProps } from 'class-variance-authority';

/** Side-docked Sheet panel of docs/architecture/ui-form-inputs.md section 7.3. */
export const sheetVariants = cva(
	[
		'bg-surface-overlay text-ink border-line fixed inset-y-0 z-50 flex w-full translate-x-0 flex-col shadow-lg outline-none',
		'transition-transform duration-200 ease-out motion-reduce:transition-none'
	],
	{
		variants: {
			side: {
				right: 'right-0 border-l starting:translate-x-full',
				left: 'left-0 border-r starting:-translate-x-full'
			},
			size: {
				sm: 'max-w-sm',
				md: 'max-w-lg',
				lg: 'max-w-[40rem]'
			}
		},
		defaultVariants: {
			side: 'right',
			size: 'md'
		}
	}
);

export type SheetVariantProps = VariantProps<typeof sheetVariants>;
export type SheetSide = NonNullable<SheetVariantProps['side']>;
export type SheetSize = NonNullable<SheetVariantProps['size']>;
