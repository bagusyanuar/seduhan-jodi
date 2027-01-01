/**
 * Which repositories run against in-memory mocks. Flip a flag to `false` once the real
 * endpoint is wired. `auth` stays `true` until the real login lands (epic #78).
 */
export const MOCK_FLAGS = { auth: true, user: true } as const;
