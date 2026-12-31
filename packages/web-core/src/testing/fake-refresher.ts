import type { TokenRefresher } from '../api/client';
import { ok, type Result } from '../result';
import type { AccessTokenDto } from '../session/me.dto';

export type RefreshStep = Result<AccessTokenDto> | (() => Promise<Result<AccessTokenDto>>);

export interface FakeRefresher extends TokenRefresher {
	calls: number;
	pushResult(step: RefreshStep): void;
}

const DEFAULT_TOKEN: AccessTokenDto = {
	access_token: 'fake-access-token',
	token_type: 'Bearer',
	expires_in: 900
};

export function createFakeRefresher(steps: RefreshStep[] = []): FakeRefresher {
	const queue = [...steps];

	return {
		calls: 0,
		pushResult(step) {
			queue.push(step);
		},
		async refresh() {
			this.calls += 1;
			const next = queue.shift();
			if (!next) return ok(DEFAULT_TOKEN);
			return typeof next === 'function' ? next() : next;
		}
	};
}
