import { dateTimeStringSchema, defineDto } from '@seduhan/web-core';
import { z } from 'zod';

export const roleRefDto = defineDto(
	'org/users#RoleRef',
	z.object({
		id: z.uuid(),
		name: z.string(),
		code: z.string().nullable().optional()
	})
);
export type RoleRefDto = z.output<typeof roleRefDto>;

export const userListItemDto = defineDto(
	'org/users#UserListItem',
	z.object({
		id: z.uuid(),
		name: z.string(),
		username: z.string(),
		email: z.email().nullable().optional(),
		status: z.enum(['active', 'inactive']),
		must_change_password: z.boolean().optional(),
		last_login_at: dateTimeStringSchema.nullable().optional(),
		roles: z.array(roleRefDto)
	})
);
export type UserListItemDto = z.output<typeof userListItemDto>;

export const createUserRequestDto = defineDto(
	'org/users#CreateUserRequest',
	z.object({
		name: z.string().min(1).max(150),
		username: z.string().regex(/^[a-z0-9][a-z0-9._-]{2,49}$/),
		email: z.email().max(254).nullable().optional(),
		role_ids: z.array(z.uuid()).min(1)
	})
);
export type CreateUserRequestDto = z.output<typeof createUserRequestDto>;

export const userDetailDto = defineDto(
	'org/users#UserDetail',
	userListItemDto.extend({
		version: z.number().int().min(1),
		active_session_count: z.number().int(),
		created_at: dateTimeStringSchema,
		updated_at: dateTimeStringSchema
	})
);
export type UserDetailDto = z.output<typeof userDetailDto>;

export const userWithTemporaryPasswordDto = defineDto(
	'org/users#UserWithTemporaryPassword',
	z.object({
		user: userDetailDto,
		temporary_password: z.string()
	})
);
export type UserWithTemporaryPasswordDto = z.output<typeof userWithTemporaryPasswordDto>;
