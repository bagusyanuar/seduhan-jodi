import type { Snippet } from 'svelte';
import type { HTMLAttributes } from 'svelte/elements';

export type AlertTone = 'info' | 'success' | 'warning' | 'danger';

export interface AlertLabels {
	dismiss?: string;
}

export type AlertProps = Omit<HTMLAttributes<HTMLDivElement>, 'title' | 'children'> & {
	tone?: AlertTone;
	title?: string;
	children?: Snippet;
	action?: Snippet;
	live?: boolean;
	onDismiss?: () => void;
	labels?: AlertLabels;
};
