import type { Snippet } from 'svelte';
import type { TriggerProps } from '../dropdown-menu/dropdown-menu.types';

/**
 * Props of docs/architecture/web-foundation.md section 6.3. `children` renders the trigger and
 * spreads `props` on its focusable element; the tooltip is never the only place for key info.
 */
export type TooltipProps = {
	content: string;
	children: Snippet<[{ props: TriggerProps }]>;
	side?: 'top' | 'right' | 'bottom' | 'left';
	class?: string;
};
