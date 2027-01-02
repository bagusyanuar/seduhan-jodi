import { describe, expect, it } from 'vitest';
import { changePasswordSchema, loginSchema } from './auth.schema';

describe('loginSchema', () => {
	it('accepts valid identifier and password', () => {
		const res = loginSchema.safeParse({ identifier: 'admin', password: 'secret' });
		expect(res.success).toBe(true);
	});

	it('trims identifier and rejects empty identifier or password', () => {
		const empty = loginSchema.safeParse({ identifier: '   ', password: '' });
		expect(empty.success).toBe(false);
		if (!empty.success) {
			const fields = empty.error.flatten().fieldErrors;
			expect(fields.identifier).toContain('Username atau email wajib diisi');
			expect(fields.password).toContain('Password wajib diisi');
		}
	});

	it('rejects identifier over 254 chars and password over 72 chars', () => {
		const res = loginSchema.safeParse({
			identifier: 'a'.repeat(255),
			password: 'p'.repeat(73)
		});
		expect(res.success).toBe(false);
		if (!res.success) {
			const fields = res.error.flatten().fieldErrors;
			expect(fields.identifier).toContain('Maksimal 254 karakter');
			expect(fields.password).toContain('Password maksimal 72 karakter');
		}
	});
});

describe('changePasswordSchema', () => {
	it('accepts a valid password change', () => {
		const res = changePasswordSchema.safeParse({
			currentPassword: 'OldPassword#1',
			newPassword: 'NewPassword#1',
			confirmPassword: 'NewPassword#1'
		});
		expect(res.success).toBe(true);
	});

	it('reports each unmet password rule', () => {
		const short = changePasswordSchema.safeParse({
			currentPassword: 'OldPassword#1',
			newPassword: 'abc',
			confirmPassword: 'abc'
		});
		expect(short.success).toBe(false);
		if (!short.success) {
			const errors = short.error.flatten().fieldErrors.newPassword ?? [];
			expect(errors).toContain('Minimal 8 karakter');
			expect(errors).toContain('Minimal 1 huruf besar');
			expect(errors).toContain('Minimal 1 angka');
			expect(errors).toContain('Minimal 1 karakter khusus');
		}
	});

	it('rejects passwords exceeding 72 UTF-8 bytes', () => {
		// 25 emoji * 4 bytes = 100 bytes, still meets length >= 8 if mixed with ASCII
		const longBytePassword = 'A1!' + '😀'.repeat(20);
		const res = changePasswordSchema.safeParse({
			currentPassword: 'OldPassword#1',
			newPassword: longBytePassword,
			confirmPassword: longBytePassword
		});
		expect(res.success).toBe(false);
		if (!res.success) {
			expect(res.error.flatten().fieldErrors.newPassword).toContain('Maksimal 72 byte');
		}
	});

	it('rejects mismatched confirmation', () => {
		const res = changePasswordSchema.safeParse({
			currentPassword: 'OldPassword#1',
			newPassword: 'NewPassword#1',
			confirmPassword: 'Different#1'
		});
		expect(res.success).toBe(false);
		if (!res.success) {
			expect(res.error.flatten().fieldErrors.confirmPassword).toContain(
				'Konfirmasi password tidak cocok'
			);
		}
	});

	it('rejects new password equal to current password', () => {
		const res = changePasswordSchema.safeParse({
			currentPassword: 'SamePassword#1',
			newPassword: 'SamePassword#1',
			confirmPassword: 'SamePassword#1'
		});
		expect(res.success).toBe(false);
		if (!res.success) {
			expect(res.error.flatten().fieldErrors.newPassword).toContain(
				'Password baru harus berbeda dari password saat ini'
			);
		}
	});
});
