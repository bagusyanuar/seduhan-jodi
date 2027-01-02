import { formatDateTime } from '@seduhan/web-core';
import { describe, expect, it } from 'vitest';
import { lockedMessage } from './locked-message';

describe('lockedMessage', () => {
	it('formats lockedUntil with datetime style', () => {
		const until = new Date('2027-01-02T07:30:00.000Z');
		expect(lockedMessage(until, 'Fallback')).toBe(
			`Akun terkunci. Coba lagi setelah ${formatDateTime(until, 'datetime')}.`
		);
	});

	it('returns fallback when lockedUntil is null or invalid', () => {
		expect(lockedMessage(null, 'Akun terkunci sementara.')).toBe('Akun terkunci sementara.');
		expect(lockedMessage(new Date('invalid'), 'Fallback')).toBe('Fallback');
	});
});
