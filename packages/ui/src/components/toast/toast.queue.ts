/** Toast queue rules of docs/architecture/web-foundation.md section 6.3, without Svelte. */

export type ToastTone = 'success' | 'error' | 'info';

export interface ToastItem {
	readonly id: number;
	readonly tone: ToastTone;
	readonly message: string;
}

export const TOAST_MAX_VISIBLE = 3;
export const TOAST_DURATION_MS = 5000;
export const TOAST_ERROR_DURATION_MS = 8000;

/** How long a toast stays: errors stay longer so they can be read. */
export function toastDuration(tone: ToastTone): number {
	return tone === 'error' ? TOAST_ERROR_DURATION_MS : TOAST_DURATION_MS;
}

/**
 * Visible toasts, oldest first. Each toast removes itself after its duration; a toast over the
 * limit pushes out the oldest. `onChange` receives a new array on every change.
 */
export class ToastQueue {
	#items: ToastItem[] = [];
	#timers = new Map<number, ReturnType<typeof setTimeout>>();
	#nextId = 1;
	readonly #onChange: (items: readonly ToastItem[]) => void;

	constructor(onChange: (items: readonly ToastItem[]) => void) {
		this.#onChange = onChange;
	}

	get items(): readonly ToastItem[] {
		return this.#items;
	}

	push(tone: ToastTone, message: string): number {
		const id = this.#nextId++;
		const items = [...this.#items, { id, tone, message }];
		while (items.length > TOAST_MAX_VISIBLE) {
			const oldest = items.shift();
			if (oldest) this.#clearTimer(oldest.id);
		}
		this.#timers.set(
			id,
			setTimeout(() => this.dismiss(id), toastDuration(tone))
		);
		this.#set(items);
		return id;
	}

	dismiss(id: number): void {
		this.#clearTimer(id);
		if (!this.#items.some((item) => item.id === id)) return;
		this.#set(this.#items.filter((item) => item.id !== id));
	}

	clear(): void {
		for (const id of this.#timers.keys()) this.#clearTimer(id);
		this.#set([]);
	}

	#clearTimer(id: number): void {
		const timer = this.#timers.get(id);
		if (timer !== undefined) clearTimeout(timer);
		this.#timers.delete(id);
	}

	#set(items: ToastItem[]): void {
		this.#items = items;
		this.#onChange(items);
	}
}
