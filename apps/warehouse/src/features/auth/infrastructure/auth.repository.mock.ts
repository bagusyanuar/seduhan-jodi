import {
	err,
	mockDelay,
	ok,
	UnauthorizedError,
	type AuthRepository,
	type Result,
	type SessionProfile,
	type TokenRefresher
} from '@seduhan/web-core';

const MOCK_ACCESS_TOKEN = 'mock-access-token';
const MOCK_DELAY_MS = 150;

/** Every org permission (docs/architecture/modules/org-contract.md section 5.11). */
const MOCK_PERMISSIONS = [
	'org.user.view',
	'org.user.manage',
	'org.user.reset_password',
	'org.role.view',
	'org.role.manage',
	'org.login_history.view',
	'org.company.manage',
	'org.company_tax.manage'
] as const;

const MOCK_PROFILE: SessionProfile = {
	user: {
		id: '0195a1b2-0000-7000-8000-000000000001',
		name: 'Admin Gudang',
		username: 'admin',
		email: 'admin@yuli.example',
		mustChangePassword: false
	},
	company: { id: '0195a1b2-0000-7000-8000-000000000002', name: 'PT Yuli Distribusi' },
	isOwner: true,
	permissions: new Set<string>(MOCK_PERMISSIONS)
};

// The mock session lives in memory only, so a full page load starts signed out
// (svelte-testing.md section 6).
let signedIn = false;

function sessionInvalid(): UnauthorizedError {
	return new UnauthorizedError({
		code: 'SESSION_INVALID',
		message: 'Sesi tidak valid. Silakan masuk kembali.',
		status: 401
	});
}

/** The temporary login: returns the fake access token and lets `mockRefresher` succeed from now on. */
export function signInMock(): string {
	signedIn = true;
	return MOCK_ACCESS_TOKEN;
}

/** Test helper: back to a visitor with no session. */
export function resetAuthMock(): void {
	signedIn = false;
}

export const mockRefresher: TokenRefresher = {
	refresh() {
		return Promise.resolve(
			signedIn
				? ok({ access_token: MOCK_ACCESS_TOKEN, token_type: 'Bearer' as const, expires_in: 900 })
				: err(sessionInvalid())
		);
	}
};

export const authRepositoryMock: AuthRepository = {
	async getMe(): Promise<Result<SessionProfile>> {
		await mockDelay(MOCK_DELAY_MS);
		return signedIn ? ok(MOCK_PROFILE) : err(sessionInvalid());
	},
	async logout(): Promise<Result<void>> {
		await mockDelay(MOCK_DELAY_MS);
		signedIn = false;
		return ok(undefined);
	}
};
