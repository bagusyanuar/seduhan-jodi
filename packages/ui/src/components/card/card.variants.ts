import { cva, type VariantProps } from 'class-variance-authority';

/** Containers carry a hairline border and no shadow (svelte-tailwind.md section 4). */
export const cardVariants = cva('border-line bg-surface text-ink flex flex-col rounded-lg border', {
	variants: {
		interactive: {
			true: 'hover:bg-surface-muted transition-colors',
			false: ''
		},
		disabled: {
			true: 'opacity-60',
			false: ''
		}
	},
	defaultVariants: { interactive: false, disabled: false }
});

export const cardBodyVariants = cva('flex-1', {
	variants: {
		padding: {
			surface: 'p-surface',
			compact: 'p-compact',
			none: ''
		}
	},
	defaultVariants: { padding: 'surface' }
});

/** Header and footer keep some padding even when the body has none (a table inside a card). */
export const cardEdgeVariants = cva('py-compact', {
	variants: {
		padding: {
			surface: 'px-surface',
			compact: 'px-compact',
			none: 'px-compact'
		}
	},
	defaultVariants: { padding: 'surface' }
});

export type CardPadding = NonNullable<VariantProps<typeof cardBodyVariants>['padding']>;
