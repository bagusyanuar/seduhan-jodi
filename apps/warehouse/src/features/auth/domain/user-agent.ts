const BROWSER_RULES: readonly { pattern: RegExp; label: string }[] = [
	{ pattern: /Edg\//, label: 'Edge' },
	{ pattern: /OPR\//, label: 'Opera' },
	{ pattern: /(?:Firefox|FxiOS)\//, label: 'Firefox' },
	{ pattern: /(?:Chrome|CriOS)\//, label: 'Chrome' },
	{ pattern: /Safari\//, label: 'Safari' }
];

const SYSTEM_RULES: readonly { pattern: RegExp; label: string }[] = [
	{ pattern: /iPhone|iPad/, label: 'iOS' },
	{ pattern: /Android/, label: 'Android' },
	{ pattern: /Windows/, label: 'Windows' },
	{ pattern: /Macintosh/, label: 'macOS' },
	{ pattern: /Linux/, label: 'Linux' }
];

export function describeUserAgent(userAgent: string | null): string {
	if (!userAgent) return 'Perangkat tidak dikenal';

	const browser = BROWSER_RULES.find((rule) => rule.pattern.test(userAgent))?.label;
	const system = SYSTEM_RULES.find((rule) => rule.pattern.test(userAgent))?.label;

	if (browser && system) return `${browser} di ${system}`;
	if (browser) return browser;
	if (system) return system;
	return 'Perangkat tidak dikenal';
}
