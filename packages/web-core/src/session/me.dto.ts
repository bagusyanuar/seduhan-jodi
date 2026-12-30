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
