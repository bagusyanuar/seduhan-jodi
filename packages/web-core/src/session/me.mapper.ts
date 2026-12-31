import type { MeDto } from './me.dto';

export interface SessionUser {
	id: string;
	name: string;
	username: string;
	email: string | null;
	mustChangePassword: boolean;
}

export interface SessionProfile {
	user: SessionUser;
	company: { id: string; name: string };
	isOwner: boolean;
	permissions: ReadonlySet<string>;
}

export function mapMeDtoToProfile(dto: MeDto): SessionProfile {
	return {
		user: {
			id: dto.user.id,
			name: dto.user.name,
			username: dto.user.username,
			email: dto.user.email ?? null,
			mustChangePassword: dto.user.must_change_password
		},
		company: {
			id: dto.company.id,
			name: dto.company.name
		},
		isOwner: dto.is_owner,
		permissions: new Set(dto.permissions)
	};
}
