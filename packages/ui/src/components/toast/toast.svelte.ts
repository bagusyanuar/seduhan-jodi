import { ToastQueue, type ToastItem } from './toast.queue';

/** One queue for the app; the single Toaster in the root layout renders it. */
const state = $state<{ items: readonly ToastItem[] }>({ items: [] });
const queue = new ToastQueue((items) => {
	state.items = items;
});

/** Short feedback after an action. Messages are Indonesian, short and direct. */
export const toast = {
	success: (message: string): number => queue.push('success', message),
	error: (message: string): number => queue.push('error', message),
	info: (message: string): number => queue.push('info', message),
	dismiss: (id: number): void => queue.dismiss(id),
	/** Used by the Toaster while the pointer or the focus is on a toast. */
	pause: (): void => queue.pause(),
	resume: (): void => queue.resume(),
	/** Removes every toast (tests, logout). */
	clear: (): void => queue.clear()
};

/** Visible toasts, oldest first; reactive. */
export function getToasts(): readonly ToastItem[] {
	return state.items;
}
