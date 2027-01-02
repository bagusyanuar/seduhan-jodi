import { accessTokenDto, currentUserDto, defineDto } from '@seduhan/web-core';
import { z } from 'zod';

export const loginRequestDto = defineDto(
	'org/auth#LoginRequest',
	z.object({
		identifier: z.string().min(3).max(254),
		password: z.string().max(72)
	})
);
export type LoginRequestDto = z.output<typeof loginRequestDto>;

export const loginResultDto = defineDto(
	'org/auth#LoginResult',
	accessTokenDto.extend({
		user: currentUserDto
	})
);
export type LoginResultDto = z.output<typeof loginResultDto>;

export const changePasswordRequestDto = defineDto(
	'org/auth#ChangePasswordRequest',
	z.object({
		current_password: z.string(),
		new_password: z.string().min(8).max(72)
	})
);
export type ChangePasswordRequestDto = z.output<typeof changePasswordRequestDto>;
