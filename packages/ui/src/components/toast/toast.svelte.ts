import { ToastQueue, type ToastItem, type ToastOptions } from './toast.queue';

/** One queue for the app; the single Toaster in the root layout renders it. */
const state = $state<{ items: readonly ToastItem[] }>({ items: [] });
const queue = new ToastQueue((items) => {
	state.items = items;
});

/** Short feedback after an action. Messages are Indonesian, short and direct. */
export const toast = {
	success: (message: string, options?: ToastOptions): number =>
		queue.push('success', message, options),
	error: (message: string, options?: ToastOptions): number => queue.push('error', message, options),
	info: (message: string, options?: ToastOptions): number => queue.push('info', message, options),
	warning: (message: string, options?: ToastOptions): number =>
		queue.push('warning', message, options),
	dismiss: (id: number): void => queue.dismiss(id),
	/** Used by the Toaster while the pointer or the focus is on a toast. */
	pause: (): void => queue.pause(),
	resume: (): void => queue.resume(),
	/** Removes every toast (tests, logout). */
	clear: (): void => queue.clear()
};

/** Sets the maximum number of timed toasts kept visible. */
export function setToastMax(max: number): void {
	queue.setMax(max);
}

/** Visible toasts, oldest first; reactive. */
export function getToasts(): readonly ToastItem[] {
	return state.items;
}
