import type { Dialog as DialogPrimitive } from 'bits-ui';
import type { Snippet } from 'svelte';
import type { DialogSize } from './dialog.variants';

/**
 * Props of docs/architecture/web-foundation.md section 6.3. Other bits-ui Dialog.Content props
 * (`escapeKeydownBehavior`, `interactOutsideBehavior`, `data-*`, ...) pass through to the panel.
 */
export type DialogProps = Omit<
	DialogPrimitive.ContentProps,
	'children' | 'child' | 'title' | 'open'
> & {
	open?: boolean;
	/** Accessible name of the dialog (`aria-labelledby`). */
	title: string;
	/** Accessible description (`aria-describedby`). */
	description?: string;
	size?: DialogSize;
	children?: Snippet;
	/** Actions, right-aligned under the content. */
	footer?: Snippet;
	onOpenChange?: (open: boolean) => void;
	/** Disables the close button in the header (ConfirmDialog while onConfirm runs). */
	closeDisabled?: boolean;
	labels?: { close?: string };
};
