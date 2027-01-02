import { z } from 'zod';

export interface CreateUserInput {
	name: string;
	username: string;
	email: string;
	roleIds: string[];
}

const USERNAME_PATTERN = /^[a-z0-9][a-z0-9._-]{2,49}$/;
const USERNAME_ERROR =
	'Username 3 sampai 50 karakter: huruf kecil, angka, titik, garis bawah, atau strip, diawali huruf atau angka';

export const createUserSchema = z.object({
	name: z.string().trim().min(1, 'Nama wajib diisi').max(150, 'Nama maksimal 150 karakter'),
	username: z.string().trim().toLowerCase().regex(USERNAME_PATTERN, USERNAME_ERROR),
	email: z
		.string()
		.trim()
		.max(254, 'Email maksimal 254 karakter')
		.refine(
			(value) => value === '' || z.email().safeParse(value).success,
			'Format email tidak valid'
		),
	roleIds: z.array(z.string()).min(1, 'Pilih minimal satu role')
}) satisfies z.ZodType<CreateUserInput>;

export const userFieldLabels: Record<string, string> = {
	name: 'Nama',
	username: 'Username',
	email: 'Email',
	roleIds: 'Role'
};
