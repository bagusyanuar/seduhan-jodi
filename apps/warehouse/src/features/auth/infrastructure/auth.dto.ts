import { accessTokenDto, currentUserDto, dateTimeStringSchema, defineDto } from '@seduhan/web-core';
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

export const updateProfileRequestDto = defineDto(
	'org/auth#UpdateProfileRequest',
	z.object({
		name: z.string().min(1).max(150)
	})
);
export type UpdateProfileRequestDto = z.output<typeof updateProfileRequestDto>;

export const sessionDto = defineDto(
	'org/auth#Session',
	z.object({
		id: z.uuid(),
		user_agent: z.string().nullable().optional(),
		ip: z.string().nullable().optional(),
		created_at: dateTimeStringSchema,
		last_used_at: dateTimeStringSchema,
		expires_at: dateTimeStringSchema.optional(),
		current: z.boolean()
	})
);
export type SessionDto = z.output<typeof sessionDto>;
