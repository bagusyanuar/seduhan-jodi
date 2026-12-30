import { cva, type VariantProps } from 'class-variance-authority';
import { FLOATING_ITEM } from '../../utils/floating';

export const dropdownMenuItemVariants = cva(FLOATING_ITEM, {
	variants: {
		tone: {
			default: 'text-ink',
			danger: 'text-danger-text'
		}
	},
	defaultVariants: { tone: 'default' }
});

export type DropdownMenuItemVariantProps = VariantProps<typeof dropdownMenuItemVariants>;
