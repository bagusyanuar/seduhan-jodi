import type { HTMLAttributes } from 'svelte/elements';

export interface DatePickerLabels {
	trigger?: string;
	clear?: string;
	previousMonth?: string;
	nextMonth?: string;
}

export type DatePickerProps = Omit<HTMLAttributes<HTMLDivElement>, 'children'> & {
	value?: string;
	min?: string;
	max?: string;
	isDateUnavailable?: (date: string) => boolean;
	id?: string;
	name?: string;
	required?: boolean;
	invalid?: boolean;
	disabled?: boolean;
	readonly?: boolean;
	onValueChange?: (value: string) => void;
	labels?: DatePickerLabels;
};
