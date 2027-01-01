import type { HTMLAttributes } from 'svelte/elements';
import type { DatePickerLabels } from '../date-picker/date-picker.types';

export interface DateRangePickerLabels extends DatePickerLabels {
	start?: string;
	end?: string;
}

export interface DateRangePreset {
	label: string;
	start: string;
	end: string;
}

export type DateRangePickerProps = Omit<HTMLAttributes<HTMLDivElement>, 'children'> & {
	start?: string;
	end?: string;
	startName?: string;
	endName?: string;
	min?: string;
	max?: string;
	maxDays?: number;
	isDateUnavailable?: (date: string) => boolean;
	presets?: DateRangePreset[];
	id?: string;
	required?: boolean;
	invalid?: boolean;
	disabled?: boolean;
	readonly?: boolean;
	onValueChange?: (range: { start: string; end: string }) => void;
	labels?: DateRangePickerLabels;
};
