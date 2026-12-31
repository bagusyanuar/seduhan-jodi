function hasControlCharOrBackslash(value: string): boolean {
	for (let i = 0; i < value.length; i++) {
		const code = value.charCodeAt(i);
		if (code <= 0x1f || code === 0x7f || code === 0x5c) {
			return true;
		}
	}
	return false;
}

export function safeRedirectTarget(value: string | null, origin: string, fallback = '/'): string {
	if (!value) return fallback;
	if (hasControlCharOrBackslash(value)) return fallback;
	if (!value.startsWith('/') || value.startsWith('//')) return fallback;

	let url: URL;
	try {
		url = new URL(value, origin);
	} catch {
		return fallback;
	}

	if (url.origin !== origin) return fallback;
	if (!url.pathname.startsWith('/') || url.pathname.startsWith('//')) return fallback;

	const normalizedPath = url.pathname.replace(/\/+$/, '').toLowerCase();
	if (normalizedPath === '/login') return fallback;

	return `${url.pathname}${url.search}${url.hash}`;
}
