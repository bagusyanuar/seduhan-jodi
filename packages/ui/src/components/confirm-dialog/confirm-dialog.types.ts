/** Props of docs/architecture/web-foundation.md section 6.3. */
export type ConfirmDialogProps = {
	open?: boolean;
	title: string;
	/** What happens when the user confirms; required (design-system.md section 5). */
	consequence: string;
	confirmLabel: string;
	/** `danger` gives the confirm button the danger look (delete, void, close period). */
	tone?: 'default' | 'danger';
	isLoading?: boolean;
	/**
	 * Runs on confirm. The dialog closes once it returns or resolves; a rejection keeps it open,
	 * so the caller can show the error (toast) and the user can retry.
	 */
	onConfirm: () => void | Promise<void>;
	onOpenChange?: (open: boolean) => void;
	labels?: { cancel?: string; close?: string };
};
