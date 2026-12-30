import axios, { type AxiosInstance, type InternalAxiosRequestConfig } from 'axios';
import { mapApiError } from '../errors/map-api-error';
import { err, ok, type Result } from '../result';
import type { AccessTokenDto } from '../session/me.dto';
import { createRefreshCoordinator, type SessionEndedReason } from './refresh';

export interface TokenRefresher {
	refresh(): Promise<Result<AccessTokenDto>>;
}

export interface ApiClientOptions {
	baseURL: string;
	timeoutMs?: number;
	getAccessToken: () => string | null;
	setAccessToken: (token: string | null) => void;
	onSessionEnded: (reason: SessionEndedReason) => void;
	onPasswordChangeRequired?: () => void;
}

export interface ApiClient extends TokenRefresher {
	readonly http: AxiosInstance;
}

const DEFAULT_TIMEOUT_MS = 15_000;
const AUTH_BYPASS_PATHS = new Set(['/auth/login', '/auth/refresh', '/auth/logout']);

function extractPath(url: string | undefined, baseURL: string): string {
	if (!url) return '';
	try {
		const base = baseURL.startsWith('http') ? baseURL : `http://localhost${baseURL}`;
		const parsed = new URL(url, base.endsWith('/') ? base : `${base}/`);
		const basePath = new URL(base).pathname.replace(/\/+$/, '');
		const fullPath = parsed.pathname;
		if (basePath && fullPath.startsWith(basePath)) {
			return fullPath.slice(basePath.length) || '/';
		}
		return fullPath;
	} catch {
		return url.split('?')[0] ?? '';
	}
}

function isAuthBypassUrl(url: string | undefined, baseURL: string): boolean {
	const path = extractPath(url, baseURL).replace(/\/+$/, '');
	return AUTH_BYPASS_PATHS.has(path);
}

interface InternalRequestConfig extends InternalAxiosRequestConfig {
	_retried?: boolean;
	_usedToken?: string | null;
}

export function createApiClient(options: ApiClientOptions): ApiClient {
	const http = axios.create({
		baseURL: options.baseURL,
		timeout: options.timeoutMs ?? DEFAULT_TIMEOUT_MS,
		withCredentials: true
	});

	const coordinator = createRefreshCoordinator({
		http,
		setAccessToken: options.setAccessToken,
		onSessionEnded: options.onSessionEnded
	});

	http.interceptors.request.use((config: InternalRequestConfig) => {
		const token = options.getAccessToken();
		config._usedToken = token;
		if (token !== null) {
			config.headers.set('Authorization', `Bearer ${token}`);
		} else {
			config.headers.delete('Authorization');
		}
		return config;
	});

	http.interceptors.response.use(
		(response) => response,
		async (error: unknown) => {
			if (!axios.isAxiosError(error) || !error.config || !error.response) {
				return Promise.reject(mapApiError(error));
			}

			const config: InternalRequestConfig = error.config;
			const mapped = mapApiError(error);

			if (mapped.status === 403 && mapped.code === 'PASSWORD_CHANGE_REQUIRED') {
				options.onPasswordChangeRequired?.();
				return Promise.reject(mapped);
			}

			const isUnauthenticated = mapped.status === 401 && mapped.code === 'UNAUTHENTICATED';
			if (
				!isUnauthenticated ||
				isAuthBypassUrl(config.url, options.baseURL) ||
				config._retried === true
			) {
				return Promise.reject(mapped);
			}

			const currentToken = options.getAccessToken();
			if (currentToken === null) {
				return Promise.reject(mapped);
			}

			const usedToken = config._usedToken ?? null;
			if (currentToken !== usedToken) {
				config._retried = true;
				return http.request(config);
			}

			const outcome = await coordinator.refreshForInterceptor();
			if (outcome.ok) {
				config._retried = true;
				return http.request(config);
			}

			return Promise.reject(outcome.error);
		}
	);

	return {
		http,
		async refresh(): Promise<Result<AccessTokenDto>> {
			const outcome = await coordinator.refreshDirect();
			return outcome.ok ? ok(outcome.data) : err(outcome.error);
		}
	};
}
