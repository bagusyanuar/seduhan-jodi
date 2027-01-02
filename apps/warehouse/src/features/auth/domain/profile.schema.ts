import { z } from 'zod';

export interface ProfileInput {
	name: string;
}

export const profileSchema = z.object({
	name: z.string().trim().min(1, 'Nama wajib diisi').max(150, 'Nama maksimal 150 karakter')
}) satisfies z.ZodType<ProfileInput>;
