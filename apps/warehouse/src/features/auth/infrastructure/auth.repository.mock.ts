import {
	err,
	LockedError,
	mockDelay,
	ok,
	UnauthorizedError,
	UnprocessableError,
	ValidationError,
	type AuthRepository,
	type Result,
	type SessionProfile,
	type TokenRefresher
} from '@seduhan/web-core';
import type { CredentialRepository } from '../domain/credential.repository';

const MOCK_ACCESS_TOKEN = 'mock-access-token';
const MOCK_DELAY_MS = 150;
const LOCK_THRESHOLD = 5;
const LOCK_DURATION_MS = 15 * 60 * 1000;
const MOCK_COMPANY = {
	id: '0195a1b2-0000-7000-8000-000000000002',
	name: 'PT Yuli Distribusi'
};

/** Every org permission (docs/architecture/modules/org-contract.md section 5.11). */
const ALL_ORG_PERMISSIONS = [
	'org.user.view',
	'org.user.manage',
	'org.user.reset_password',
	'org.role.view',
	'org.role.manage',
	'org.login_history.view',
	'org.company.manage',
	'org.company_tax.manage'
] as const;

interface MockAccountSeed {
	id: string;
	name: string;
	username: string;
	email: string;
	password: string;
	isOwner: boolean;
	permissions: readonly string[];
	mustChangePassword: boolean;
	alwaysLocked?: boolean;
}

const INITIAL_ACCOUNTS: readonly MockAccountSeed[] = [
	{
		id: '0195a1b2-0000-7000-8000-000000000001',
		name: 'Admin Gudang',
		username: 'admin',
		email: 'admin@yuli.example',
		password: 'Rahasia#2027',
		isOwner: true,
		permissions: ALL_ORG_PERMISSIONS,
		mustChangePassword: false
	},
	{
		id: '0195a1b2-0000-7000-8000-000000000003',
		name: 'Admin Kantor',
		username: 'kantor',
		email: 'kantor@yuli.example',
		password: 'Rahasia#2027',
		isOwner: false,
		permissions: ALL_ORG_PERMISSIONS.filter((p) => p !== 'org.company_tax.manage'),
		mustChangePassword: false
	},
	{
		id: '0195a1b2-0000-7000-8000-000000000004',
		name: 'Staf Gudang',
		username: 'staf',
		email: 'staf@yuli.example',
		password: 'Rahasia#2027',
		isOwner: false,
		permissions: [],
		mustChangePassword: false
	},
	{
		id: '0195a1b2-0000-7000-8000-000000000005',
		name: 'User Baru',
		username: 'baru',
		email: 'baru@yuli.example',
		password: 'Sementara#2027',
		isOwner: false,
		permissions: [],
		mustChangePassword: true
	},
	{
		id: '0195a1b2-0000-7000-8000-000000000006',
		name: 'Akun Terkunci',
		username: 'terkunci',
		email: 'terkunci@yuli.example',
		password: 'Rahasia#2027',
		isOwner: false,
		permissions: [],
		mustChangePassword: false,
		alwaysLocked: true
	}
];

interface MutableAccount {
	id: string;
	name: string;
	username: string;
	email: string;
	password: string;
	isOwner: boolean;
	permissions: Set<string>;
	mustChangePassword: boolean;
	alwaysLocked: boolean;
}

function createInitialAccounts(): MutableAccount[] {
	return INITIAL_ACCOUNTS.map((seed) => ({
		id: seed.id,
		name: seed.name,
		username: seed.username,
		email: seed.email,
		password: seed.password,
		isOwner: seed.isOwner,
		permissions: new Set(seed.permissions),
		mustChangePassword: seed.mustChangePassword,
		alwaysLocked: seed.alwaysLocked ?? false
	}));
}

let accounts: MutableAccount[] = createInitialAccounts();
let activeUsername: string | null = null;
const failureCounts = new Map<string, number>();
const lockedUntilByIdentifier = new Map<string, Date>();

function sessionInvalid(): UnauthorizedError {
	return new UnauthorizedError({
		code: 'SESSION_INVALID',
		message: 'Sesi tidak valid. Silakan masuk kembali.',
		status: 401
	});
}

function invalidCredentials(): UnauthorizedError {
	return new UnauthorizedError({
		code: 'INVALID_CREDENTIALS',
		message: 'Email/username atau password salah',
		status: 401
	});
}

function accountLocked(until: Date): LockedError {
	return new LockedError({
		code: 'ACCOUNT_LOCKED',
		message: 'Akun terkunci sementara.',
		status: 423,
		lockedUntil: until
	});
}

function toProfile(account: MutableAccount): SessionProfile {
	return {
		user: {
			id: account.id,
			name: account.name,
			username: account.username,
			email: account.email,
			mustChangePassword: account.mustChangePassword
		},
		company: MOCK_COMPANY,
		isOwner: account.isOwner,
		permissions: new Set(account.permissions)
	};
}

function findAccount(normalizedIdentifier: string): MutableAccount | undefined {
	return accounts.find(
		(a) =>
			a.username.toLowerCase() === normalizedIdentifier ||
			a.email.toLowerCase() === normalizedIdentifier
	);
}

/** Test helper: resets active session, lockouts, and account passwords/flags. */
export function resetAuthMock(): void {
	activeUsername = null;
	accounts = createInitialAccounts();
	failureCounts.clear();
	lockedUntilByIdentifier.clear();
}

export const mockRefresher: TokenRefresher = {
	refresh() {
		return Promise.resolve(
			activeUsername !== null
				? ok({ access_token: MOCK_ACCESS_TOKEN, token_type: 'Bearer' as const, expires_in: 900 })
				: err(sessionInvalid())
		);
	}
};

export const authRepositoryMock: AuthRepository = {
	async getMe(): Promise<Result<SessionProfile>> {
		await mockDelay(MOCK_DELAY_MS);
		if (activeUsername === null) return err(sessionInvalid());
		const account = accounts.find((a) => a.username === activeUsername);
		return account ? ok(toProfile(account)) : err(sessionInvalid());
	},
	async logout(): Promise<Result<void>> {
		await mockDelay(MOCK_DELAY_MS);
		activeUsername = null;
		return ok(undefined);
	}
};

export const credentialRepositoryMock: CredentialRepository = {
	async login(identifier: string, password: string): Promise<Result<{ accessToken: string }>> {
		await mockDelay(MOCK_DELAY_MS);
		const normalized = identifier.trim().toLowerCase();
		const account = findAccount(normalized);

		if (account?.alwaysLocked) {
			return err(accountLocked(new Date(Date.now() + LOCK_DURATION_MS)));
		}

		const existingLock = lockedUntilByIdentifier.get(normalized);
		if (existingLock && existingLock.getTime() > Date.now()) {
			return err(accountLocked(existingLock));
		}

		if (!account || account.password !== password) {
			const failures = (failureCounts.get(normalized) ?? 0) + 1;
			failureCounts.set(normalized, failures);
			if (failures >= LOCK_THRESHOLD) {
				const until = new Date(Date.now() + LOCK_DURATION_MS);
				lockedUntilByIdentifier.set(normalized, until);
				return err(accountLocked(until));
			}
			return err(invalidCredentials());
		}

		failureCounts.delete(normalized);
		lockedUntilByIdentifier.delete(normalized);
		activeUsername = account.username;
		return ok({ accessToken: MOCK_ACCESS_TOKEN });
	},

	async changePassword(currentPassword: string, newPassword: string): Promise<Result<void>> {
		await mockDelay(MOCK_DELAY_MS);
		if (activeUsername === null) return err(sessionInvalid());
		const account = accounts.find((a) => a.username === activeUsername);
		if (!account) return err(sessionInvalid());

		if (account.password !== currentPassword) {
			return err(
				new UnprocessableError({
					code: 'CURRENT_PASSWORD_WRONG',
					message: 'Password saat ini salah.',
					status: 422
				})
			);
		}

		if (newPassword === currentPassword) {
			return err(
				new ValidationError({
					code: 'VALIDATION_ERROR',
					message: 'Validasi gagal.',
					status: 422,
					fieldErrors: {
						new_password: ['Password baru harus berbeda dari password saat ini']
					}
				})
			);
		}

		account.password = newPassword;
		account.mustChangePassword = false;
		return ok(undefined);
	}
};
