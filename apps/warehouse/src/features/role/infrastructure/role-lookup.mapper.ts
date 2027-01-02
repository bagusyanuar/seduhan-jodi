import type { RoleOption } from '../domain/role-lookup.entity';
import type { RoleLookupItemDto } from './role-lookup.dto';

export function mapRoleLookupItemDtoToEntity(dto: RoleLookupItemDto): RoleOption {
	return {
		id: dto.id,
		name: dto.name,
		code: dto.code ?? null
	};
}
