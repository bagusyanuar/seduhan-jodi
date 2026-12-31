import { z } from 'zod';
import { defineDto } from '../contract/registry';

export const accessTokenDto = defineDto(
	'org/auth#AccessToken',
	z.object({
		access_token: z.string(),
		token_type: z.enum(['Bearer']),
		expires_in: z.number().int()
	})
);
export type AccessTokenDto = z.output<typeof accessTokenDto>;

export const currentUserDto = defineDto(
	'org/auth#CurrentUser',
	z.object({
		id: z.uuid(),
		name: z.string(),
		username: z.string(),
		email: z.email().nullable().optional(),
		must_change_password: z.boolean()
	})
);
export type CurrentUserDto = z.output<typeof currentUserDto>;

export const meDto = defineDto(
	'org/auth#Me',
	z.object({
		user: currentUserDto,
		company: z.object({
			id: z.uuid(),
			name: z.string()
		}),
		is_owner: z.boolean(),
		permissions: z.array(z.string())
	})
);
export type MeDto = z.output<typeof meDto>;
