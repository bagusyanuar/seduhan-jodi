import { z } from 'zod';

export interface LoginInput {
	identifier: string;
	password: string;
}

export const loginSchema = z.object({
	identifier: z
		.string()
		.trim()
		.min(1, 'Username atau email wajib diisi')
		.max(254, 'Maksimal 254 karakter'),
	password: z.string().min(1, 'Password wajib diisi').max(72, 'Password maksimal 72 karakter')
}) satisfies z.ZodType<LoginInput>;

export interface ChangePasswordInput {
	currentPassword: string;
	newPassword: string;
	confirmPassword: string;
}

const utf8Encoder = new TextEncoder();

export const PASSWORD_RULES: readonly string[] = [
	'Minimal 8 karakter',
	'Maksimal 72 byte',
	'Minimal 1 huruf besar',
	'Minimal 1 angka',
	'Minimal 1 karakter khusus'
];

export const changePasswordSchema = z
	.object({
		currentPassword: z.string().min(1, 'Password saat ini wajib diisi'),
		newPassword: z.string().superRefine((val, ctx) => {
			if (val.length < 8) {
				ctx.addIssue({ code: 'custom', message: 'Minimal 8 karakter' });
			}
			if (utf8Encoder.encode(val).length > 72) {
				ctx.addIssue({ code: 'custom', message: 'Maksimal 72 byte' });
			}
			if (!/[A-Z]/.test(val)) {
				ctx.addIssue({ code: 'custom', message: 'Minimal 1 huruf besar' });
			}
			if (!/[0-9]/.test(val)) {
				ctx.addIssue({ code: 'custom', message: 'Minimal 1 angka' });
			}
			if (!/[^A-Za-z0-9]/.test(val)) {
				ctx.addIssue({ code: 'custom', message: 'Minimal 1 karakter khusus' });
			}
		}),
		confirmPassword: z.string().min(1, 'Konfirmasi password wajib diisi')
	})
	.superRefine((data, ctx) => {
		if (data.confirmPassword !== data.newPassword) {
			ctx.addIssue({
				code: 'custom',
				path: ['confirmPassword'],
				message: 'Konfirmasi password tidak cocok'
			});
		}
		if (
			data.currentPassword !== '' &&
			data.newPassword !== '' &&
			data.newPassword === data.currentPassword
		) {
			ctx.addIssue({
				code: 'custom',
				path: ['newPassword'],
				message: 'Password baru harus berbeda dari password saat ini'
			});
		}
	}) satisfies z.ZodType<ChangePasswordInput>;
