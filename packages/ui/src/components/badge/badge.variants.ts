import { cva, type VariantProps } from 'class-variance-authority';

/** Status tones only; colored text uses <tone>-text, never <tone>-solid; no font-mono. */
export const badgeVariants = cva(
	'gap-tight px-tight inline-flex items-center rounded-md border py-0.5 text-sm font-medium whitespace-nowrap',
	{
		variants: {
			tone: {
				neutral: 'border-line bg-surface-muted text-ink',
				success: 'border-success-line bg-success-surface text-success-text',
				warning: 'border-warning-line bg-warning-surface text-warning-text',
				danger: 'border-danger-line bg-danger-surface text-danger-text',
				info: 'border-info-line bg-info-surface text-info-text'
			}
		},
		defaultVariants: { tone: 'neutral' }
	}
);

export type BadgeTone = NonNullable<VariantProps<typeof badgeVariants>['tone']>;
