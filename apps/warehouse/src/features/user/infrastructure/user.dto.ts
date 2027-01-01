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
