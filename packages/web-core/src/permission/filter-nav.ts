import type { SessionProfile } from '../session/me.mapper';
import { can } from './can';

export function filterNav<T extends { permission?: string; children?: T[] }>(
	items: readonly T[],
	profile: SessionProfile | null
): T[] {
	const result: T[] = [];

	for (const item of items) {
		if (item.permission !== undefined && !can(profile, item.permission)) {
			continue;
		}
		if (item.children !== undefined) {
			const children = filterNav(item.children, profile);
			if (children.length === 0) {
				continue;
			}
			result.push({ ...item, children });
			continue;
		}
		result.push(item);
	}

	return result;
}
