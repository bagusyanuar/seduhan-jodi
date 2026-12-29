import { cva, type VariantProps } from 'class-variance-authority';
import { DISABLED_STATE, FOCUS_RING } from '../../utils/interactive';

/**
 * Button looks of docs/architecture/web-foundation.md section 6.2. Hover and active only
 * apply while the button is not disabled; a disabled link is dimmed through aria-disabled.
 */
export const buttonVariants = cva(
	[
		'gap-tight inline-flex shrink-0 cursor-pointer items-center justify-center rounded-md text-sm font-medium whitespace-nowrap transition-colors select-none',
		FOCUS_RING,
		DISABLED_STATE,
		'aria-disabled:pointer-events-none aria-disabled:opacity-50'
	],
	{
		variants: {
			variant: {
				primary:
					'bg-brand-solid text-brand-fg not-disabled:hover:bg-brand-solid-hover not-disabled:active:bg-brand-solid-hover',
				secondary:
					'border-line text-ink not-disabled:hover:bg-surface-muted not-disabled:active:bg-surface-muted border bg-transparent',
				ghost:
					'text-ink not-disabled:hover:bg-surface-muted not-disabled:active:bg-surface-muted bg-transparent',
				danger:
					'bg-danger-solid text-danger-fg not-disabled:hover:bg-danger-solid/90 not-disabled:active:bg-danger-solid/80'
			},
			size: {
				md: 'px-control-x h-9',
				sm: 'px-compact h-8',
				icon: 'size-9'
			}
		},
		defaultVariants: {
			variant: 'secondary',
			size: 'md'
		}
	}
);

export type ButtonVariantProps = VariantProps<typeof buttonVariants>;
export type ButtonVariant = NonNullable<ButtonVariantProps['variant']>;
export type ButtonSize = NonNullable<ButtonVariantProps['size']>;
