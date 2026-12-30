import type { AxiosInstance } from 'axios';
import type { AppError } from '../errors/app-error';
import { mapApiError } from '../errors/map-api-error';
import { accessTokenDto, type AccessTokenDto } from '../session/me.dto';
import { parseApiResponse } from './parse';

const REFRESH_LOCK_NAME = 'seduhan.auth.refresh';
const SUPERSEDED_RETRY_DELAY_MS = 250;

export type SessionEndedReason = 'session_invalid' | 'refresh_superseded';

export type RefreshOutcome =
	| { ok: true; data: AccessTokenDto }
	| { ok: false; error: AppError; sessionEndedReason: SessionEndedReason | null };

export interface RefreshCoordinatorOptions {
	http: AxiosInstance;
	setAccessToken: (token: string | null) => void;
	onSessionEnded: (reason: SessionEndedReason) => void;
}

function sleep(ms: number): Promise<void> {
	return new Promise((resolve) => setTimeout(resolve, ms));
}

async function withRefreshLock<T>(fn: () => Promise<T>): Promise<T> {
	if (
		typeof navigator !== 'undefined' &&
		navigator.locks &&
		typeof navigator.locks.request === 'function'
	) {
		return navigator.locks.request(REFRESH_LOCK_NAME, fn);
	}
	return fn();
}

export function createRefreshCoordinator(options: RefreshCoordinatorOptions): {
	refreshDirect: () => Promise<RefreshOutcome>;
	refreshForInterceptor: () => Promise<RefreshOutcome>;
} {
	let inFlight: Promise<RefreshOutcome> | null = null;
	let notifyEndedInCycle = false;

	async function postRefresh(): Promise<AccessTokenDto> {
		const response = await options.http.post('/auth/refresh');
		return parseApiResponse(accessTokenDto, response.data);
	}

	function mapFailure(error: unknown): RefreshOutcome {
		const mapped = mapApiError(error);
		if (mapped.status === 409 && mapped.code === 'REFRESH_SUPERSEDED') {
			options.setAccessToken(null);
			return { ok: false, error: mapped, sessionEndedReason: 'refresh_superseded' };
		}
		if (mapped.status === 401 && mapped.code === 'SESSION_INVALID') {
			options.setAccessToken(null);
			return { ok: false, error: mapped, sessionEndedReason: 'session_invalid' };
		}
		return { ok: false, error: mapped, sessionEndedReason: null };
	}

	async function executeRefresh(): Promise<RefreshOutcome> {
		try {
			const data = await postRefresh();
			options.setAccessToken(data.access_token);
			return { ok: true, data };
		} catch (firstError) {
			const firstMapped = mapApiError(firstError);
			if (firstMapped.status === 409 && firstMapped.code === 'REFRESH_SUPERSEDED') {
				await sleep(SUPERSEDED_RETRY_DELAY_MS);
				try {
					const data = await postRefresh();
					options.setAccessToken(data.access_token);
					return { ok: true, data };
				} catch (secondError) {
					return mapFailure(secondError);
				}
			}
			return mapFailure(firstError);
		}
	}

	function runSingleFlight(fromInterceptor: boolean): Promise<RefreshOutcome> {
		if (fromInterceptor) {
			notifyEndedInCycle = true;
		}
		if (inFlight) {
			return inFlight;
		}

		inFlight = withRefreshLock(executeRefresh)
			.then((outcome) => {
				if (!outcome.ok && outcome.sessionEndedReason !== null && notifyEndedInCycle) {
					options.onSessionEnded(outcome.sessionEndedReason);
				}
				return outcome;
			})
			.catch((error: unknown): RefreshOutcome => {
				return { ok: false, error: mapApiError(error), sessionEndedReason: null };
			})
			.finally(() => {
				inFlight = null;
				notifyEndedInCycle = false;
			});

		return inFlight;
	}

	return {
		refreshDirect: () => runSingleFlight(false),
		refreshForInterceptor: () => runSingleFlight(true)
	};
}
