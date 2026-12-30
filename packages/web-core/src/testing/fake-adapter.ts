import {
	AxiosError,
	AxiosHeaders,
	type AxiosAdapter,
	type AxiosResponse,
	type InternalAxiosRequestConfig
} from 'axios';

export interface FakeResponseSpec {
	status: number;
	data?: unknown;
	headers?: Record<string, string>;
	delayMs?: number;
}

export type FakeRouteHandler = (
	config: InternalAxiosRequestConfig,
	callIndex: number
) => FakeResponseSpec | Promise<FakeResponseSpec>;

export interface RecordedRequest {
	method: string;
	url: string;
	withCredentials: boolean;
	authorization: string | undefined;
	config: InternalAxiosRequestConfig;
}

export interface FakeAdapterController {
	adapter: AxiosAdapter;
	requests: RecordedRequest[];
	reset(): void;
}

function normalizePath(url: string | undefined, baseURL: string | undefined): string {
	if (!url) return '/';
	try {
		const base = baseURL
			? baseURL.startsWith('http')
				? baseURL
				: `http://localhost${baseURL}`
			: 'http://localhost';
		const parsed = new URL(url, base.endsWith('/') ? base : `${base}/`);
		const basePath = baseURL ? new URL(base).pathname.replace(/\/+$/, '') : '';
		if (basePath && parsed.pathname.startsWith(basePath)) {
			return parsed.pathname.slice(basePath.length) || '/';
		}
		return parsed.pathname;
	} catch {
		return url.split('?')[0] ?? '/';
	}
}

export function createFakeAdapter(routes: Record<string, FakeRouteHandler>): FakeAdapterController {
	const requests: RecordedRequest[] = [];
	const routeCounts = new Map<string, number>();

	const adapter: AxiosAdapter = async (config) => {
		const method = (config.method ?? 'get').toUpperCase();
		const path = normalizePath(config.url, config.baseURL);
		const key = `${method} ${path}`;

		const authHeader = config.headers.get('Authorization');
		requests.push({
			method,
			url: path,
			withCredentials: Boolean(config.withCredentials),
			authorization: typeof authHeader === 'string' ? authHeader : undefined,
			config
		});

		const handler = routes[key] ?? routes[path];
		if (!handler) {
			throw new AxiosError(
				`No fake route registered for ${key}`,
				'ERR_BAD_REQUEST',
				config,
				undefined,
				{
					status: 404,
					statusText: 'Not Found',
					headers: new AxiosHeaders(),
					config,
					data: { success: false, data: null, error: { code: 'NOT_FOUND', message: 'Not found' } }
				}
			);
		}

		const count = (routeCounts.get(key) ?? 0) + 1;
		routeCounts.set(key, count);

		const spec = await handler(config, count);
		if (spec.delayMs !== undefined && spec.delayMs > 0) {
			await new Promise((resolve) => setTimeout(resolve, spec.delayMs));
		}
		const response: AxiosResponse = {
			status: spec.status,
			statusText: String(spec.status),
			headers: new AxiosHeaders(spec.headers ?? {}),
			config,
			data: spec.data
		};

		if (spec.status >= 400) {
			throw new AxiosError(
				`Request failed with status code ${spec.status}`,
				spec.status >= 500 ? 'ERR_BAD_RESPONSE' : 'ERR_BAD_REQUEST',
				config,
				undefined,
				response
			);
		}

		return response;
	};

	return {
		adapter,
		requests,
		reset() {
			requests.length = 0;
			routeCounts.clear();
		}
	};
}

export interface FakeLocks {
	request<T>(_name: string, callback: () => Promise<T>): Promise<T>;
	readonly acquireCount: number;
}

export function createFakeLocks(): FakeLocks {
	let tail: Promise<void> = Promise.resolve();
	let acquireCount = 0;

	return {
		get acquireCount() {
			return acquireCount;
		},
		request<T>(_name: string, callback: () => Promise<T>): Promise<T> {
			acquireCount += 1;
			const next = tail.then(() => callback());
			tail = next.then(
				() => undefined,
				() => undefined
			);
			return next;
		}
	};
}
