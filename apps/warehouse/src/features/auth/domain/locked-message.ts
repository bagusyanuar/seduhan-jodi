import { formatDateTime } from '@seduhan/web-core';

export function lockedMessage(lockedUntil: Date | null, fallback: string): string {
	if (lockedUntil === null || Number.isNaN(lockedUntil.getTime())) {
		return fallback;
	}
	return `Akun terkunci. Coba lagi setelah ${formatDateTime(lockedUntil, 'datetime')}.`;
}
