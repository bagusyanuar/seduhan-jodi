import { parseDateTime } from '@seduhan/web-core';
import type { CreatedUser, User, UserRoleRef } from '../domain/user.entity';
import type { CreateUserInput } from '../domain/user.schema';
import type {
	CreateUserRequestDto,
	RoleRefDto,
	UserListItemDto,
	UserWithTemporaryPasswordDto
} from './user.dto';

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

export function mapCreateUserInputToDto(input: CreateUserInput): CreateUserRequestDto {
	const trimmedEmail = input.email.trim();
	return {
		name: input.name.trim(),
		username: input.username.trim().toLowerCase(),
		email: trimmedEmail === '' ? null : trimmedEmail,
		role_ids: input.roleIds
	};
}

export function mapUserWithTemporaryPasswordDtoToEntity(
	dto: UserWithTemporaryPasswordDto
): CreatedUser {
	return {
		user: mapUserListItemDtoToEntity(dto.user),
		temporaryPassword: dto.temporary_password
	};
}
