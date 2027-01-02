import type { Tooltip as TooltipPrimitive } from 'bits-ui';
import type { Snippet } from 'svelte';
import type { TriggerProps } from '../dropdown-menu/dropdown-menu.types';

/**
 * Props of docs/architecture/web-foundation.md section 6.3. `children` renders the trigger and
 * spreads `props` on its focusable element; the tooltip is never the only place for key info.
 * `class` and other bits-ui Tooltip.Content props pass through to the tooltip panel.
 */
export type TooltipProps = Omit<TooltipPrimitive.ContentProps, 'children' | 'child' | 'content'> & {
	content: string;
	children: Snippet<[{ props: TriggerProps }]>;
	side?: 'top' | 'right' | 'bottom' | 'left';
	disabled?: boolean;
};
