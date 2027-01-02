const useMock = import.meta.env.VITE_MOCK === 'true';

/**
 * Which repositories run against in-memory mocks. Set `VITE_MOCK=true` in `.env.local` to work
 * without a running API; an entry stays `true` only when its backend endpoint does not exist yet.
 */
export const MOCK_FLAGS = {
	auth: useMock,
	company: useMock,
	user: useMock,
	role: useMock
} as const;
