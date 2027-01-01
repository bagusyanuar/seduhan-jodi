import type { HTMLInputAttributes } from 'svelte/elements';
import type { MoneyRejectReason } from './money-input';

export type MoneyFieldLabels = {
	fraction?: string;
	invalid?: string;
	tooLarge?: string;
	negative?: string;
};

export type MoneyFieldProps = Omit<
	HTMLInputAttributes,
	'value' | 'type' | 'inputmode' | 'children'
> & {
	value?: number | null;
	allowNegative?: boolean;
	showCurrency?: boolean;
	align?: 'left' | 'right';
	/** Sets `aria-invalid` and the danger border; defaults to the surrounding FormField's error state. */
	invalid?: boolean;
	onReject?: (reason: MoneyRejectReason) => void;
	labels?: MoneyFieldLabels;
};
