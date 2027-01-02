import { parseDateTime } from '@seduhan/web-core';
import type { AccountSession } from '../domain/account-session.entity';
import type { SessionDto, UpdateProfileRequestDto } from './auth.dto';

export function mapSessionDtoToEntity(dto: SessionDto): AccountSession {
	return {
		id: dto.id,
		userAgent: dto.user_agent ?? null,
		ip: dto.ip ?? null,
		createdAt: parseDateTime(dto.created_at),
		lastUsedAt: parseDateTime(dto.last_used_at),
		isCurrent: dto.current
	};
}

export function mapUpdateNameToDto(name: string): UpdateProfileRequestDto {
	return { name };
}
