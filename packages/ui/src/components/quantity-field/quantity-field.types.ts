import type { HTMLInputAttributes } from 'svelte/elements';
import type { QuantityRejectReason } from './quantity-input';

export type QuantityFieldLabels = {
	fraction?: string;
	invalid?: string;
	tooLarge?: string;
	negative?: string;
};

export type QuantityFieldProps = Omit<
	HTMLInputAttributes,
	'value' | 'type' | 'inputmode' | 'children'
> & {
	value?: string;
	maxFractionDigits?: number;
	allowNegative?: boolean;
	unit?: string;
	align?: 'left' | 'right';
	/** Sets `aria-invalid` and the danger border; defaults to the surrounding FormField's error state. */
	invalid?: boolean;
	onReject?: (reason: QuantityRejectReason) => void;
	labels?: QuantityFieldLabels;
};
