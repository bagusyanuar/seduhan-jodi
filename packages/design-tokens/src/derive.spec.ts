import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { beforeAll, describe, expect, it } from 'vitest';
import {
	TokenBuildError,
	contrast,
	deriveBrand,
	formatOklch,
	hueDistance,
	parseColor,
	parseSeed,
	type BrandSeed,
	type DeriveContext
} from './derive.ts';
import { loadSources } from './sources.ts';
import { brandRoleNames, buildTokens, type TokenSources } from './tokens.ts';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');

const PLACEHOLDER: BrandSeed = {
	$description: 'Placeholder netral sampai identitas client ada',
	primary: 'oklch(20.5% 0 0)',
	primaryDark: 'oklch(98.5% 0 0)',
	neutral: { hue: 0, chroma: 0 }
};

/** Tailwind 4.3.5 `neutral`, which the placeholder seed must reproduce. */
const NEUTRAL = {
	'50': 'oklch(98.5% 0 0)',
	'100': 'oklch(97% 0 0)',
	'200': 'oklch(92.2% 0 0)',
	'300': 'oklch(87% 0 0)',
	'400': 'oklch(70.8% 0 0)',
	'500': 'oklch(55.6% 0 0)',
	'600': 'oklch(43.9% 0 0)',
	'700': 'oklch(37.1% 0 0)',
	'800': 'oklch(26.9% 0 0)',
	'900': 'oklch(20.5% 0 0)',
	'950': 'oklch(14.5% 0 0)'
} as const;
const WHITE = 'oklch(100% 0 0)';

let sources: TokenSources;
let context: DeriveContext;

function primitive(path: string): string {
	const [hue, step] = path.split('.');
	const group = sources.primitives[hue!] as Record<string, { $value: string }>;
	return step === undefined ? (group as unknown as { $value: string }).$value : group[step]!.$value;
}

function derive(seed: BrandSeed) {
	return deriveBrand('test', seed, context);
}

function failure(run: () => unknown): string[] {
	try {
		run();
	} catch (error) {
		if (error instanceof TokenBuildError) return error.problems;
		throw error;
	}
	throw new Error('expected a TokenBuildError');
}

beforeAll(async () => {
	sources = await loadSources(root);
	const lightRefs = sources.semantic.light.role as Record<string, { $value: string }>;
	const resolveRole = (role: string) => primitive(lightRefs[role]!.$value.slice(1, -1));
	context = {
		status: ['danger-solid', 'warning-solid', 'success-solid', 'info-solid'].map((role) => ({
			role,
			color: resolveRole(role)
		})),
		chart: [1, 2, 3, 4, 5, 6].map((n) => ({
			role: `chart-${n}`,
			color: resolveRole(`chart-${n}`)
		})),
		white: primitive('white')
	};
});

describe('placeholder seed', () => {
	it('produces the neutral ramp of Tailwind 4.3.5', () => {
		const brand = derive(PLACEHOLDER);
		for (const [step, value] of Object.entries(NEUTRAL)) {
			expect(formatOklch(brand.ramps.neutral[step as keyof typeof NEUTRAL])).toBe(value);
		}
	});

	it('produces the roles of section 5.3 and the hover values of the hover rule', async () => {
		const { json } = await buildTokens({ ...sources, seeds: { warehouse: PLACEHOLDER } });
		const brand = json.brands.warehouse!;
		const expected: Record<'light' | 'dark', Record<string, string>> = {
			light: {
				canvas: NEUTRAL['50'],
				surface: WHITE,
				'surface-subtle': NEUTRAL['50'],
				'surface-muted': NEUTRAL['100'],
				'surface-raised': WHITE,
				'surface-overlay': WHITE,
				ink: NEUTRAL['900'],
				'ink-muted': NEUTRAL['600'],
				'ink-subtle': NEUTRAL['500'],
				'ink-disabled': NEUTRAL['400'],
				'ink-inverse': WHITE,
				line: NEUTRAL['200'],
				'line-subtle': NEUTRAL['100'],
				'line-strong': NEUTRAL['300'],
				'brand-solid': 'oklch(20.5% 0 0)',
				'brand-solid-hover': 'oklch(28.5% 0 0)',
				'brand-fg': WHITE,
				'brand-surface': NEUTRAL['100'],
				'brand-line': NEUTRAL['300'],
				'accent-solid': 'oklch(20.5% 0 0)',
				'accent-fg': WHITE,
				'accent-surface': NEUTRAL['100'],
				'accent-line': NEUTRAL['300'],
				'danger-solid': primitive('red.600'),
				'danger-fg': WHITE,
				'danger-surface': primitive('red.50'),
				'danger-line': primitive('red.200'),
				'danger-text': primitive('red.700'),
				'success-solid': primitive('green.700'),
				'success-fg': WHITE,
				'success-surface': primitive('green.50'),
				'success-line': primitive('green.200'),
				'success-text': primitive('green.700'),
				'warning-solid': primitive('amber.500'),
				'warning-fg': primitive('amber.950'),
				'warning-surface': primitive('amber.50'),
				'warning-line': primitive('amber.200'),
				'warning-text': primitive('amber.700'),
				'info-solid': primitive('blue.600'),
				'info-fg': WHITE,
				'info-surface': primitive('blue.50'),
				'info-line': primitive('blue.200'),
				'info-text': primitive('blue.700'),
				sidebar: NEUTRAL['100'],
				'sidebar-active': NEUTRAL['200'],
				overlay: 'oklch(0% 0 0 / 0.4)',
				'focus-ring': primitive('blue.500'),
				'chart-1': primitive('blue.600'),
				'chart-2': primitive('teal.600'),
				'chart-3': primitive('amber.500'),
				'chart-4': primitive('violet.600'),
				'chart-5': primitive('pink.600'),
				'chart-6': primitive('lime.600')
			},
			dark: {
				canvas: NEUTRAL['950'],
				surface: NEUTRAL['900'],
				'surface-subtle': NEUTRAL['900'],
				'surface-muted': NEUTRAL['800'],
				'surface-raised': NEUTRAL['800'],
				'surface-overlay': NEUTRAL['800'],
				ink: NEUTRAL['50'],
				'ink-muted': NEUTRAL['400'],
				'ink-subtle': NEUTRAL['500'],
				'ink-disabled': NEUTRAL['600'],
				'ink-inverse': NEUTRAL['900'],
				line: NEUTRAL['800'],
				'line-subtle': NEUTRAL['900'],
				'line-strong': NEUTRAL['700'],
				'brand-solid': 'oklch(98.5% 0 0)',
				'brand-solid-hover': 'oklch(90.5% 0 0)',
				'brand-fg': NEUTRAL['950'],
				'brand-surface': NEUTRAL['800'],
				'brand-line': NEUTRAL['600'],
				'accent-solid': 'oklch(98.5% 0 0)',
				'accent-fg': NEUTRAL['950'],
				'accent-surface': NEUTRAL['800'],
				'accent-line': NEUTRAL['600'],
				'danger-solid': primitive('red.600'),
				'danger-fg': WHITE,
				'danger-surface': primitive('red.950'),
				'danger-line': primitive('red.900'),
				'danger-text': primitive('red.300'),
				'success-solid': primitive('green.700'),
				'success-fg': WHITE,
				'success-surface': primitive('green.950'),
				'success-line': primitive('green.900'),
				'success-text': primitive('green.300'),
				'warning-solid': primitive('amber.400'),
				'warning-fg': primitive('amber.950'),
				'warning-surface': primitive('amber.950'),
				'warning-line': primitive('amber.900'),
				'warning-text': primitive('amber.300'),
				'info-solid': primitive('blue.600'),
				'info-fg': WHITE,
				'info-surface': primitive('blue.950'),
				'info-line': primitive('blue.900'),
				'info-text': primitive('blue.300'),
				sidebar: NEUTRAL['950'],
				'sidebar-active': NEUTRAL['800'],
				overlay: 'oklch(0% 0 0 / 0.6)',
				'focus-ring': primitive('blue.400'),
				'chart-1': primitive('blue.400'),
				'chart-2': primitive('teal.400'),
				'chart-3': primitive('amber.400'),
				'chart-4': primitive('violet.400'),
				'chart-5': primitive('pink.400'),
				'chart-6': primitive('lime.400')
			}
		};
		expect(brand.light).toEqual(expected.light);
		expect(brand.dark).toEqual(expected.dark);
	});

	it('produces no warnings', () => {
		expect(derive(PLACEHOLDER).warnings).toEqual([]);
	});
});

describe('seed defaults', () => {
	const teal: BrandSeed = { primary: '#0f766e', neutral: { hue: 286, chroma: 0.016 } };

	it('uses primary.400 for the dark brand-solid when primaryDark is missing', () => {
		const brand = derive(teal);
		expect(formatOklch(brand.computed.dark['brand-solid'])).toBe(
			formatOklch(brand.ramps.primary['400'])
		);
	});

	it('makes accent-* equal brand-* when the seed has no accent', () => {
		const brand = derive(teal);
		for (const mode of ['light', 'dark'] as const) {
			const roles = brand.computed[mode];
			expect(roles['accent-solid']).toEqual(roles['brand-solid']);
			expect(roles['accent-fg']).toEqual(roles['brand-fg']);
		}
		expect(brand.ramps.accent).toEqual(brand.ramps.primary);
	});

	it('derives accent roles from the accent field when it is set', () => {
		const brand = derive({ ...teal, accent: 'oklch(45% 0.12 300)' });
		expect(formatOklch(brand.computed.light['accent-solid'])).toBe('oklch(45% 0.12 300)');
		expect(formatOklch(brand.computed.dark['accent-solid'])).toBe(
			formatOklch(brand.ramps.accent['400'])
		);
	});
});

describe('contrast check', () => {
	it('measures WCAG 2 contrast', () => {
		expect(contrast(parseColor('#fff')!, parseColor('#000')!)).toBeCloseTo(21, 5);
	});

	it('fails a brand whose foreground stays below 4.5:1 on solid or hover', () => {
		const problems = failure(() => derive({ primary: '#787878', neutral: { hue: 0, chroma: 0 } }));
		expect(problems.some((p) => p.includes('mode light') && p.includes('brand-solid'))).toBe(true);
		expect(problems.every((p) => p.includes('brand "test"'))).toBe(true);
	});
});

describe('status hue check', () => {
	const nearDanger: BrandSeed = { primary: 'oklch(50% 0.2 30)', neutral: { hue: 0, chroma: 0 } };

	it('fails a brand hue close to danger without semanticHueWaiver', () => {
		const problems = failure(() => derive(nearDanger));
		expect(problems).toHaveLength(1);
		expect(problems[0]).toContain('danger-solid');
		expect(problems[0]).toContain('semanticHueWaiver');
	});

	it('passes the same hue with semanticHueWaiver', () => {
		expect(() =>
			derive({ ...nearDanger, semanticHueWaiver: 'Merah adalah warna logo client' })
		).not.toThrow();
	});

	it('skips colors with chroma below 0.03', () => {
		expect(() =>
			derive({ primary: 'oklch(40% 0.02 30)', neutral: { hue: 0, chroma: 0 } })
		).not.toThrow();
	});
});

describe('circular hue difference', () => {
	it('treats hue 359 as close to hue 1', () => {
		expect(hueDistance(359, 1)).toBe(2);
		expect(hueDistance(1, 359)).toBe(2);
		expect(hueDistance(10, 200)).toBe(170);
	});

	it('warns about a brand hue of 359 near chart-5 (pink.600) without failing', () => {
		const brand = derive({ primary: 'oklch(45% 0.15 359)', neutral: { hue: 0, chroma: 0 } });
		expect(brand.warnings).toHaveLength(1);
		expect(brand.warnings[0]).toContain('chart-5');
	});
});

describe('seed validation', () => {
	it('fails accentDark without accent', () => {
		const problems = failure(() =>
			parseSeed('test', { primary: '#000', accentDark: '#fff', neutral: { hue: 0, chroma: 0 } })
		);
		expect(problems).toEqual(['brand "test": "accentDark" is set without "accent"']);
	});

	it('fails a missing required field, an invalid color, and an unknown field', () => {
		const problems = failure(() => parseSeed('test', { primary: 'not-a-color', colour: 1 }));
		expect(problems).toEqual([
			'brand "test": unknown seed field "colour"',
			'brand "test": field "primary" is not a valid CSS color',
			'brand "test": required field "neutral" ({ hue, chroma }) is missing'
		]);
	});

	it('accepts the placeholder seed', () => {
		expect(parseSeed('warehouse', PLACEHOLDER)).toEqual(PLACEHOLDER);
	});
});

describe('two-brand output', () => {
	const cafe: BrandSeed = { primary: '#155e75', neutral: { hue: 60, chroma: 0.012 } };

	function blocks(css: string): { selector: string; names: string[] }[] {
		return [...css.matchAll(/^(\S[^{\n]*?) \{\n([\s\S]*?)\n\}$/gm)].map((match) => ({
			selector: match[1]!,
			names: [...match[2]!.matchAll(/--([\w*-]+):/g)].map((m) => m[1]!)
		}));
	}

	it('renders the block order and the brand-role set of section 5.1', async () => {
		const { css } = await buildTokens({
			...sources,
			seeds: { warehouse: PLACEHOLDER, cafe }
		});
		const parsed = blocks(css);
		expect(parsed.map((b) => b.selector)).toEqual([
			'@theme static',
			"[data-theme='dark']",
			"[data-brand='cafe']",
			"[data-brand='cafe'][data-theme='dark']"
		]);

		const brandRoles = brandRoleNames(sources.semantic).map((role) => `color-${role}`);
		const allRoles = Object.keys(sources.semantic.light.role).map((role) => `color-${role}`);
		expect(parsed[0]!.names[0]).toBe('color-*');
		expect(parsed[0]!.names.filter((n) => n.startsWith('color-') && n !== 'color-*')).toEqual(
			allRoles
		);
		expect(parsed[1]!.names).toEqual(allRoles);
		expect(parsed[2]!.names).toEqual(brandRoles);
		expect(parsed[3]!.names).toEqual(brandRoles);
		expect(brandRoles).not.toContain('color-danger-solid');
		expect(brandRoles).toContain('color-surface');
		expect(css).toMatchSnapshot();
	});
});
