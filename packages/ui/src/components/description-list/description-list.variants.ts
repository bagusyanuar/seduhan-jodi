import { cva, type VariantProps } from 'class-variance-authority';

/** Responsive `<dl>` grid of docs/architecture/ui-form-inputs.md section 7.2. */
export const descriptionListVariants = cva('gap-x-surface gap-y-loose grid grid-cols-1', {
	variants: {
		columns: {
			1: 'md:grid-cols-1',
			2: 'md:grid-cols-2',
			3: 'md:grid-cols-3'
		}
	},
	defaultVariants: { columns: 2 }
});

export const descriptionListSpanVariants = cva('flex min-w-0 flex-col gap-1', {
	variants: {
		span: {
			1: '',
			2: 'md:col-span-2',
			3: 'md:col-span-3'
		}
	},
	defaultVariants: { span: 1 }
});

export type DescriptionListVariantProps = VariantProps<typeof descriptionListVariants>;
