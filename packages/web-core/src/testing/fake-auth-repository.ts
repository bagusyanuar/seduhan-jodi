import { ok, type Result } from '../result';
import type { AuthRepository } from '../session/auth.repository';
import type { SessionProfile } from '../session/me.mapper';

export interface FakeAuthRepositoryOptions {
	meResults?: Array<Result<SessionProfile> | (() => Promise<Result<SessionProfile>>)>;
	logoutResults?: Array<Result<void> | (() => Promise<Result<void>>)>;
}

export interface FakeAuthRepository extends AuthRepository {
	getMeCalls: number;
	logoutCalls: number;
	pushMeResult(result: Result<SessionProfile> | (() => Promise<Result<SessionProfile>>)): void;
	pushLogoutResult(result: Result<void> | (() => Promise<Result<void>>)): void;
}

const DEFAULT_PROFILE: SessionProfile = {
	user: {
		id: '0195a1b2-0000-7000-8000-000000000001',
		name: 'Admin Gudang',
		username: 'admin',
		email: 'admin@yuli.id',
		mustChangePassword: false
	},
	company: {
		id: '0195a1b2-0000-7000-8000-000000000002',
		name: 'PT Yuli'
	},
	isOwner: true,
	permissions: new Set(['org.user.view', 'org.user.manage'])
};

export function createFakeAuthRepository(
	options: FakeAuthRepositoryOptions = {}
): FakeAuthRepository {
	const meQueue = [...(options.meResults ?? [])];
	const logoutQueue = [...(options.logoutResults ?? [])];

	return {
		getMeCalls: 0,
		logoutCalls: 0,
		pushMeResult(result) {
			meQueue.push(result);
		},
		pushLogoutResult(result) {
			logoutQueue.push(result);
		},
		async getMe() {
			this.getMeCalls += 1;
			const next = meQueue.shift();
			if (!next) return ok(DEFAULT_PROFILE);
			return typeof next === 'function' ? next() : next;
		},
		async logout() {
			this.logoutCalls += 1;
			const next = logoutQueue.shift();
			if (!next) return ok(undefined);
			return typeof next === 'function' ? next() : next;
		}
	};
}
