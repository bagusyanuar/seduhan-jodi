import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ToastQueue, toastDuration, type ToastItem } from './toast.queue';

describe('ToastQueue', () => {
	let seen: readonly ToastItem[];
	let queue: ToastQueue;

	beforeEach(() => {
		vi.useFakeTimers();
		seen = [];
		queue = new ToastQueue((items) => (seen = items));
	});

	afterEach(() => {
		vi.useRealTimers();
	});

	it('shows at most three: a fourth toast hides the oldest', () => {
		queue.push('info', 'satu');
		queue.push('info', 'dua');
		queue.push('info', 'tiga');
		queue.push('info', 'empat');
		expect(seen.map((item) => item.message)).toEqual(['dua', 'tiga', 'empat']);
	});

	it('removes info and success after 5 s, error after 8 s', () => {
		queue.push('info', 'info');
		queue.push('success', 'sukses');
		queue.push('error', 'gagal');
		vi.advanceTimersByTime(4999);
		expect(seen).toHaveLength(3);
		vi.advanceTimersByTime(1);
		expect(seen.map((item) => item.message)).toEqual(['gagal']);
		vi.advanceTimersByTime(2999);
		expect(seen).toHaveLength(1);
		vi.advanceTimersByTime(1);
		expect(seen).toEqual([]);
	});

	it('does not fire the timer of a toast that was pushed out', () => {
		const onChange = vi.fn();
		const counted = new ToastQueue(onChange);
		for (const message of ['a', 'b', 'c', 'd']) counted.push('info', message);
		onChange.mockClear();
		vi.advanceTimersByTime(5000);
		// a was pushed out earlier: only b, c, d leave now.
		expect(onChange).toHaveBeenCalledTimes(3);
		expect(counted.items).toEqual([]);
	});

	it('dismisses one toast by id and ignores an unknown id', () => {
		const first = queue.push('info', 'satu');
		queue.push('info', 'dua');
		queue.dismiss(first);
		queue.dismiss(999);
		expect(seen.map((item) => item.message)).toEqual(['dua']);
	});

	it('keeps toasts while paused and continues with the time they had left', () => {
		queue.push('info', 'info');
		vi.advanceTimersByTime(3000);
		queue.pause();
		vi.advanceTimersByTime(60_000);
		expect(seen).toHaveLength(1);
		queue.resume();
		vi.advanceTimersByTime(1999);
		expect(seen).toHaveLength(1);
		vi.advanceTimersByTime(1);
		expect(seen).toEqual([]);
	});

	it('starts a toast pushed while paused only on resume', () => {
		queue.pause();
		queue.push('error', 'gagal');
		vi.advanceTimersByTime(20_000);
		expect(seen).toHaveLength(1);
		queue.resume();
		vi.advanceTimersByTime(8000);
		expect(seen).toEqual([]);
	});

	it('gives each toast a new id', () => {
		expect(queue.push('info', 'a')).not.toBe(queue.push('info', 'b'));
	});

	it('stores optional description, action, and persistent fields', () => {
		const onClick = vi.fn();
		queue.push('info', 'Judul', {
			description: 'Keterangan',
			action: { label: 'Urungkan', onClick },
			persistent: true
		});
		expect(seen[0]).toMatchObject({
			message: 'Judul',
			description: 'Keterangan',
			persistent: true
		});
		expect(seen[0]?.action?.label).toBe('Urungkan');
	});

	it('keeps warning and action toasts for 8 s', () => {
		queue.push('warning', 'peringatan');
		queue.push('info', 'dengan aksi', { action: { label: 'Buka', onClick: vi.fn() } });
		vi.advanceTimersByTime(5000);
		expect(seen).toHaveLength(2);
		vi.advanceTimersByTime(3000);
		expect(seen).toEqual([]);
	});

	it('never removes persistent toasts by timer, limit, or resume, but clear() removes them', () => {
		queue.push('warning', 'tetap', { persistent: true });
		queue.push('info', 'satu');
		queue.push('info', 'dua');
		queue.push('info', 'tiga');
		queue.push('info', 'empat');
		expect(seen.map((item) => item.message)).toEqual(['tetap', 'dua', 'tiga', 'empat']);

		queue.pause();
		queue.resume();
		vi.advanceTimersByTime(60_000);
		expect(seen.map((item) => item.message)).toEqual(['tetap']);

		queue.clear();
		expect(seen).toEqual([]);
	});

	it('respects max of 1 and 5 for timed toasts', () => {
		queue.setMax(1);
		queue.push('info', 'satu');
		queue.push('info', 'dua');
		expect(seen.map((item) => item.message)).toEqual(['dua']);

		queue.setMax(5);
		for (const m of ['a', 'b', 'c', 'd', 'e']) queue.push('info', m);
		expect(seen.map((item) => item.message)).toEqual(['a', 'b', 'c', 'd', 'e']);
	});
});

describe('toastDuration', () => {
	it('is 8000 ms for error, warning, or action toasts, and 5000 ms otherwise', () => {
		expect(toastDuration('error')).toBe(8000);
		expect(toastDuration('warning')).toBe(8000);
		expect(toastDuration('info', true)).toBe(8000);
		expect(toastDuration('success', true)).toBe(8000);
		expect(toastDuration('success')).toBe(5000);
		expect(toastDuration('info')).toBe(5000);
	});
});
