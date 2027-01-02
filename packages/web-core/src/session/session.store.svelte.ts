import type { TokenRefresher } from '../api/client';
import { type AppError, UnauthorizedError } from '../errors/app-error';
import { isErrorCode } from '../errors/is-error-code';
import { err, type Result } from '../result';
import type { AuthRepository } from './auth.repository';
import type { SessionProfile } from './me.mapper';

export type SessionStatus = 'unknown' | 'authenticated' | 'anonymous';

export interface SessionStoreDeps {
	refresher: TokenRefresher;
	repository: AuthRepository;
}

export class SessionStore {
	readonly #refresher: TokenRefresher;
	readonly #repository: AuthRepository;

	#status = $state<SessionStatus>('unknown');
	#profile = $state<SessionProfile | null>(null);
	#bootError = $state<AppError | null>(null);
	#accessToken = $state<string | null>(null);
	#initPromise: Promise<SessionStatus> | null = null;
	#generation = 0;

	constructor(deps: SessionStoreDeps) {
		this.#refresher = deps.refresher;
		this.#repository = deps.repository;
	}

	get status(): SessionStatus {
		return this.#status;
	}

	get profile(): SessionProfile | null {
		return this.#profile;
	}

	get bootError(): AppError | null {
		return this.#bootError;
	}

	get accessToken(): string | null {
		return this.#accessToken;
	}

	init(): Promise<SessionStatus> {
		if (this.#status !== 'unknown') {
			return Promise.resolve(this.#status);
		}
		if (this.#initPromise !== null) {
			return this.#initPromise;
		}
		this.#initPromise = this.#runInit().finally(() => {
			this.#initPromise = null;
		});
		return this.#initPromise;
	}

	retryInit(): Promise<SessionStatus> {
		this.#bootError = null;
		return this.init();
	}

	async signIn(accessToken: string): Promise<Result<SessionProfile>> {
		this.#generation += 1;
		this.setAccessToken(accessToken);
		const result = await this.#repository.getMe();
		if (result.success) {
			this.#profile = result.data;
			this.#status = 'authenticated';
			this.#bootError = null;
		} else {
			this.#accessToken = null;
		}
		return result;
	}

	async reloadProfile(): Promise<Result<SessionProfile>> {
		if (this.#status !== 'authenticated') {
			return err(
				new UnauthorizedError({
					code: 'SESSION_INVALID',
					message: 'Sesi tidak aktif.',
					status: 401
				})
			);
		}
		const gen = this.#generation;
		const result = await this.#repository.getMe();
		if (this.#generation !== gen) {
			return err(
				new UnauthorizedError({
					code: 'SESSION_INVALID',
					message: 'Sesi telah berakhir.',
					status: 401
				})
			);
		}
		if (result.success) {
			this.#profile = result.data;
		}
		return result;
	}

	async signOut(): Promise<void> {
		this.#generation += 1;
		try {
			await this.#repository.logout();
		} finally {
			this.#accessToken = null;
			this.#profile = null;
			this.#bootError = null;
			this.#status = 'anonymous';
		}
	}

	end(): void {
		this.#generation += 1;
		this.#accessToken = null;
		this.#profile = null;
		this.#bootError = null;
		this.#status = 'anonymous';
	}

	setAccessToken(token: string | null): void {
		this.#accessToken = token;
	}

	async #runInit(): Promise<SessionStatus> {
		const gen = this.#generation;
		const refreshResult = await this.#refresher.refresh();
		if (this.#generation !== gen) {
			return this.#status;
		}
		if (!refreshResult.success) {
			if (isErrorCode(refreshResult.error, 'SESSION_INVALID', 'REFRESH_SUPERSEDED')) {
				this.#accessToken = null;
				this.#profile = null;
				this.#bootError = null;
				this.#status = 'anonymous';
				return 'anonymous';
			}
			this.#bootError = refreshResult.error;
			return 'unknown';
		}

		this.setAccessToken(refreshResult.data.access_token);
		const meResult = await this.#repository.getMe();
		if (this.#generation !== gen) {
			return this.#status;
		}
		if (!meResult.success) {
			if (meResult.error.status === 401) {
				this.#accessToken = null;
				this.#profile = null;
				this.#bootError = null;
				this.#status = 'anonymous';
				return 'anonymous';
			}
			this.#bootError = meResult.error;
			return 'unknown';
		}

		this.#profile = meResult.data;
		this.#bootError = null;
		this.#status = 'authenticated';
		return 'authenticated';
	}
}

export function createSessionStore(deps: SessionStoreDeps): SessionStore {
	return new SessionStore(deps);
}
