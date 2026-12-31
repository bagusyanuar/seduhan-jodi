import type { SessionProfile } from '../session/me.mapper';

export function can(profile: SessionProfile | null, code: string): boolean {
	return profile !== null && profile.permissions.has(code);
}

export function canAny(profile: SessionProfile | null, codes: readonly string[]): boolean {
	return profile !== null && codes.some((code) => profile.permissions.has(code));
}
