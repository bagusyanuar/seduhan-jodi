export function resolveRepository<T>(
	useMock: boolean,
	createMock: () => T,
	createImpl: () => T
): T {
	return useMock ? createMock() : createImpl();
}

export function mockDelay(ms = 400): Promise<void> {
	return new Promise((resolve) => setTimeout(resolve, ms));
}

export function hasActiveMock(flags: Record<string, boolean>): boolean {
	return Object.values(flags).some(Boolean);
}
