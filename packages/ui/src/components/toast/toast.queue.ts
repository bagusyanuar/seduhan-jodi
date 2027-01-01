/** Toast queue rules of docs/architecture/web-foundation.md section 6.3, without Svelte. */

export type ToastTone = 'success' | 'error' | 'info' | 'warning';

export interface ToastAction {
	label: string;
	onClick: () => void;
}

export interface ToastOptions {
	description?: string;
	action?: ToastAction;
	persistent?: boolean;
}

export interface ToastItem {
	readonly id: number;
	readonly tone: ToastTone;
	readonly message: string;
	readonly description?: string;
	readonly action?: ToastAction;
	readonly persistent?: boolean;
}

export const TOAST_MAX_VISIBLE = 3;
export const TOAST_DURATION_MS = 5000;
export const TOAST_ERROR_DURATION_MS = 8000;

/** How long a toast stays: error, warning, and action toasts stay longer so they can be read. */
export function toastDuration(tone: ToastTone, hasAction = false): number {
	return tone === 'error' || tone === 'warning' || hasAction
		? TOAST_ERROR_DURATION_MS
		: TOAST_DURATION_MS;
}

interface ToastTimer {
	handle: ReturnType<typeof setTimeout> | undefined;
	/** Time left when paused; while running, the time the toast leaves. */
	remaining: number;
	deadline: number;
}

/**
 * Visible toasts, oldest first. Each timed toast removes itself after its duration; a timed toast
 * over the limit pushes out the oldest timed toast. Persistent toasts have no timer and are never
 * pushed out. While paused (pointer or focus on the toasts) no toast leaves.
 * `onChange` receives a new array on every change.
 */
export class ToastQueue {
	#items: ToastItem[] = [];
	#timers = new Map<number, ToastTimer>();
	#nextId = 1;
	#max = TOAST_MAX_VISIBLE;
	#paused = false;
	readonly #onChange: (items: readonly ToastItem[]) => void;

	constructor(onChange: (items: readonly ToastItem[]) => void) {
		this.#onChange = onChange;
	}

	get items(): readonly ToastItem[] {
		return this.#items;
	}

	setMax(max: number): void {
		const normalized = Math.max(1, Math.floor(max));
		if (normalized === this.#max) return;
		this.#max = normalized;
		const items = this.#trimTimed([...this.#items]);
		if (items.length !== this.#items.length) this.#set(items);
	}

	push(tone: ToastTone, message: string, options?: ToastOptions): number {
		const id = this.#nextId++;
		const item: ToastItem = {
			id,
			tone,
			message,
			...(options?.description !== undefined ? { description: options.description } : {}),
			...(options?.action !== undefined ? { action: options.action } : {}),
			...(options?.persistent !== undefined ? { persistent: options.persistent } : {})
		};
		const items = this.#trimTimed([...this.#items, item]);
		if (!item.persistent) {
			const timer: ToastTimer = {
				handle: undefined,
				remaining: toastDuration(tone, Boolean(item.action)),
				deadline: 0
			};
			this.#timers.set(id, timer);
			if (!this.#paused) this.#start(id, timer);
		}
		this.#set(items);
		return id;
	}

	#trimTimed(items: ToastItem[]): ToastItem[] {
		let timedCount = items.reduce((count, item) => count + (item.persistent ? 0 : 1), 0);
		while (timedCount > this.#max) {
			const oldestTimedIndex = items.findIndex((item) => !item.persistent);
			if (oldestTimedIndex === -1) break;
			const [oldest] = items.splice(oldestTimedIndex, 1);
			if (oldest) this.#clearTimer(oldest.id);
			timedCount--;
		}
		return items;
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
