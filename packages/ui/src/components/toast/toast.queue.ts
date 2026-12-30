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

interface ToastTimer {
	handle: ReturnType<typeof setTimeout> | undefined;
	/** Time left when paused; while running, the time the toast leaves. */
	remaining: number;
	deadline: number;
}

/**
 * Visible toasts, oldest first. Each toast removes itself after its duration; a toast over the
 * limit pushes out the oldest. While paused (pointer or focus on the toasts) no toast leaves.
 * `onChange` receives a new array on every change.
 */
export class ToastQueue {
	#items: ToastItem[] = [];
	#timers = new Map<number, ToastTimer>();
	#nextId = 1;
	#paused = false;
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
		const timer: ToastTimer = { handle: undefined, remaining: toastDuration(tone), deadline: 0 };
		this.#timers.set(id, timer);
		if (!this.#paused) this.#start(id, timer);
		this.#set(items);
		return id;
	}

	dismiss(id: number): void {
		this.#clearTimer(id);
		if (!this.#items.some((item) => item.id === id)) return;
		this.#set(this.#items.filter((item) => item.id !== id));
	}

	/** Stops every countdown, so a toast under the pointer or the keyboard focus stays. */
	pause(): void {
		if (this.#paused) return;
		this.#paused = true;
		const now = Date.now();
		for (const timer of this.#timers.values()) {
			if (timer.handle !== undefined) clearTimeout(timer.handle);
			timer.handle = undefined;
			timer.remaining = Math.max(0, timer.deadline - now);
		}
	}

	/** Restarts every countdown with the time it had left. */
	resume(): void {
		if (!this.#paused) return;
		this.#paused = false;
		for (const [id, timer] of this.#timers) this.#start(id, timer);
	}

	clear(): void {
		for (const id of this.#timers.keys()) this.#clearTimer(id);
		this.#set([]);
	}

	#start(id: number, timer: ToastTimer): void {
		timer.deadline = Date.now() + timer.remaining;
		timer.handle = setTimeout(() => this.dismiss(id), timer.remaining);
	}

	#clearTimer(id: number): void {
		const timer = this.#timers.get(id);
		if (timer?.handle !== undefined) clearTimeout(timer.handle);
		this.#timers.delete(id);
	}

	#set(items: ToastItem[]): void {
		this.#items = items;
		this.#onChange(items);
	}
}
