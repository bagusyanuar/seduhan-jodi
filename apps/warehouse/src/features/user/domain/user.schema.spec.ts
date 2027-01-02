import { describe, expect, it } from 'vitest';
import { createUserSchema } from './user.schema';

const VALID_ROLE_ID = '0195a1b2-0000-7000-8000-000000000103';

describe('createUserSchema', () => {
	it('accepts valid input and normalizes username to lowercase trimmed', () => {
		const parsed = createUserSchema.safeParse({
			name: ' Andi Gudang ',
			username: ' Andi.Gudang ',
			email: '',
			roleIds: [VALID_ROLE_ID]
		});

		expect(parsed.success).toBe(true);
		if (parsed.success) {
			expect(parsed.data.name).toBe('Andi Gudang');
			expect(parsed.data.username).toBe('andi.gudang');
			expect(parsed.data.email).toBe('');
		}
	});

	it('rejects invalid usernames: too short, too long, leading dot, space', () => {
		for (const username of ['ab', 'a'.repeat(51), '.andi', 'andi gudang']) {
			const parsed = createUserSchema.safeParse({
				name: 'Andi',
				username,
				email: '',
				roleIds: [VALID_ROLE_ID]
			});
			expect(parsed.success).toBe(false);
		}
	});

	it('allows empty email and rejects invalid email', () => {
		const emptyEmail = createUserSchema.safeParse({
			name: 'Andi',
			username: 'andi.gudang',
			email: '   ',
			roleIds: [VALID_ROLE_ID]
		});
		expect(emptyEmail.success).toBe(true);

		const invalidEmail = createUserSchema.safeParse({
			name: 'Andi',
			username: 'andi.gudang',
			email: 'bukan-email',
			roleIds: [VALID_ROLE_ID]
		});
		expect(invalidEmail.success).toBe(false);
	});

	it('requires at least one role', () => {
		const parsed = createUserSchema.safeParse({
			name: 'Andi',
			username: 'andi.gudang',
			email: '',
			roleIds: []
		});
		expect(parsed.success).toBe(false);
		if (!parsed.success) {
			expect(parsed.error.issues[0]?.message).toBe('Pilih minimal satu role');
		}
	});
});
