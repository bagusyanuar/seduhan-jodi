import type { RadioGroup as RadioGroupPrimitive } from 'bits-ui';

export interface RadioGroupItem {
	value: string;
	label: string;
	description?: string;
	disabled?: boolean;
}

export type RadioGroupProps = Omit<RadioGroupPrimitive.RootProps, 'children' | 'child'> & {
	items: RadioGroupItem[];
	/** Sets `aria-invalid` and the danger border; defaults to the surrounding FormField's error state. */
	invalid?: boolean;
};
