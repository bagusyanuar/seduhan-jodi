export type UserStatus = 'active' | 'inactive';

export interface UserRoleRef {
	id: string;
	name: string;
	code: string | null;
}

export interface User {
	id: string;
	name: string;
	username: string;
	email: string | null;
	status: UserStatus;
	mustChangePassword: boolean;
	lastLoginAt: Date | null;
	roles: UserRoleRef[];
}

export interface CreatedUser {
	user: User;
	temporaryPassword: string;
}
