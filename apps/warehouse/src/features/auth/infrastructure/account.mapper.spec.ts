import { describe, expect, it } from 'vitest';
import { mapSessionDtoToEntity } from './account.mapper';

describe('mapSessionDtoToEntity', () => {
	it('maps missing and null ip and user_agent to null', () => {
		const missing = mapSessionDtoToEntity({
			id: '0195a1b2-0000-7000-8000-000000000001',
			created_at: '2027-01-01T08:00:00Z',
			last_used_at: '2027-01-02T09:00:00Z',
			current: true
		});
		expect(missing.ip).toBeNull();
		expect(missing.userAgent).toBeNull();
		expect(missing.isCurrent).toBe(true);
		expect(missing.createdAt).toBeInstanceOf(Date);
		expect(missing.lastUsedAt).toBeInstanceOf(Date);

		const nulled = mapSessionDtoToEntity({
			id: '0195a1b2-0000-7000-8000-000000000002',
			user_agent: null,
			ip: null,
			created_at: '2027-01-01T08:00:00Z',
			last_used_at: '2027-01-02T09:00:00Z',
			current: false
		});
		expect(nulled.ip).toBeNull();
		expect(nulled.userAgent).toBeNull();
		expect(nulled.isCurrent).toBe(false);
	});
});
