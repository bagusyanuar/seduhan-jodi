import { cva } from 'class-variance-authority';
import { DISABLED_STATE, FOCUS_RING } from '../../utils/interactive';

export const sidebarLinkVariants = cva(
	[
		'gap-cozy px-compact text-ink flex min-h-9 items-center rounded-md py-1.5 text-sm font-medium transition-colors',
		FOCUS_RING,
		DISABLED_STATE
	],
	{
		variants: {
			current: {
				true: 'bg-sidebar-active',
				false: 'hover:bg-sidebar-active active:bg-sidebar-active'
			}
		},
		defaultVariants: { current: false }
	}
);
