import { cva, type VariantProps } from 'class-variance-authority';
import { FLOATING_SURFACE } from '../../utils/floating';

export const toasterVariants = cva(
	'gap-cozy pointer-events-none fixed z-60 flex max-h-[calc(100dvh-2rem)] w-[min(24rem,calc(100vw-2rem))] overflow-y-auto',
	{
		variants: {
			position: {
				'top-left': 'top-4 left-4 flex-col-reverse',
				'top-center': 'top-4 left-1/2 -translate-x-1/2 flex-col-reverse',
				'top-right': 'top-4 right-4 flex-col-reverse',
				'bottom-left': 'bottom-4 left-4 flex-col',
				'bottom-center': 'bottom-4 left-1/2 -translate-x-1/2 flex-col',
				'bottom-right': 'right-4 bottom-4 flex-col'
			}
		},
		defaultVariants: { position: 'bottom-right' }
	}
);

export type ToasterPosition = NonNullable<VariantProps<typeof toasterVariants>['position']>;

/** A toast is a floating surface; the tone shows on the icon, not as a fill. */
export const toastVariants = cva(
	[FLOATING_SURFACE, 'gap-cozy p-compact pointer-events-auto flex w-full items-start text-sm'],
	{
		variants: {
			tone: {
				success: '',
				error: 'border-danger-line',
				warning: 'border-warning-line',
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
			warning: 'text-warning-text',
			info: 'text-info-text'
		}
	},
	defaultVariants: { tone: 'info' }
});

export type ToastVariantProps = VariantProps<typeof toastVariants>;
