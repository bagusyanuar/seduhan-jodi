import { cva, type VariantProps } from 'class-variance-authority';
import { FLOATING_SURFACE } from '../../utils/floating';

/** A toast is a floating surface; the tone shows on the icon, not as a fill. */
export const toastVariants = cva(
	[FLOATING_SURFACE, 'gap-cozy p-compact pointer-events-auto flex w-full items-start text-sm'],
	{
		variants: {
			tone: {
				success: '',
				error: 'border-danger-line',
				info: ''
			}
		},
		defaultVariants: { tone: 'info' }
	}
);

export const toastIconVariants = cva('mt-0.5 size-4 shrink-0', {
	variants: {
		tone: {
			success: 'text-success-text',
			error: 'text-danger-text',
			info: 'text-info-text'
		}
	},
	defaultVariants: { tone: 'info' }
});

export type ToastVariantProps = VariantProps<typeof toastVariants>;
