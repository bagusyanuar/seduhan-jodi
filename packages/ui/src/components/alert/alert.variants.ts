import { cva } from 'class-variance-authority';

export const alertVariants = cva('p-compact gap-cozy flex items-start rounded-md border', {
	variants: {
		tone: {
			info: 'bg-info-surface border-info-line',
			success: 'bg-success-surface border-success-line',
			warning: 'bg-warning-surface border-warning-line',
			danger: 'bg-danger-surface border-danger-line'
		}
	},
	defaultVariants: {
		tone: 'info'
	}
});
