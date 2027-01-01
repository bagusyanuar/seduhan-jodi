import { parseDateTime } from '@seduhan/web-core';
import type { User, UserRoleRef } from '../domain/user.entity';
import type { RoleRefDto, UserListItemDto } from './user.dto';

export function mapRoleRefDtoToEntity(dto: RoleRefDto): UserRoleRef {
	return {
		id: dto.id,
		name: dto.name,
		code: dto.code ?? null
	};
}

export function mapUserListItemDtoToEntity(dto: UserListItemDto): User {
	return {
		id: dto.id,
		name: dto.name,
		username: dto.username,
		email: dto.email ?? null,
		status: dto.status,
		mustChangePassword: dto.must_change_password ?? false,
		lastLoginAt: dto.last_login_at ? parseDateTime(dto.last_login_at) : null,
		roles: dto.roles.map(mapRoleRefDtoToEntity)
	};
}
