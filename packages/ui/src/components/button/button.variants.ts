import { cva, type VariantProps } from 'class-variance-authority';
import { FOCUS_RING } from '../../utils/interactive';

/** Button looks of docs/architecture/web-foundation.md section 6.2. */
export const buttonVariants = cva(
	[
		'gap-tight inline-flex shrink-0 cursor-pointer items-center justify-center rounded-md text-sm font-medium whitespace-nowrap transition-colors select-none',
		FOCUS_RING,
		'disabled:cursor-not-allowed disabled:opacity-50',
		'aria-disabled:pointer-events-none aria-disabled:opacity-50'
	],
	{
		variants: {
			variant: {
				primary:
					'bg-brand-solid text-brand-fg hover:bg-brand-solid-hover active:bg-brand-solid-hover',
				secondary:
					'border-line text-ink hover:bg-surface-muted active:bg-surface-muted border bg-transparent',
				ghost: 'text-ink hover:bg-surface-muted active:bg-surface-muted bg-transparent',
				danger: 'bg-danger-solid text-danger-fg hover:bg-danger-solid/90 active:bg-danger-solid/80'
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
