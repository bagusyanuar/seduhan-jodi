import { clampChroma, converter, parse, wcagContrast, type Oklch } from 'culori';

/**
 * Brand derivation (docs/architecture/web-foundation.md sections 5.6 and 5.7):
 * a seed file becomes three ramps (neutral, primary, accent) plus the computed
 * brand and accent roles for light and dark, with the build-time checks.
 */

export const STEPS = [
	'50',
	'100',
	'200',
	'300',
	'400',
	'500',
	'600',
	'700',
	'800',
	'900',
	'950'
] as const;
export type Step = (typeof STEPS)[number];
export type Ramp = Record<Step, Oklch>;
export type Mode = 'light' | 'dark';

/** Lightness of Tailwind 4.3.5 `neutral`, so a seed with chroma 0 reproduces that palette. */
const LIGHTNESS: Record<Step, number> = {
	'50': 0.985,
	'100': 0.97,
	'200': 0.922,
	'300': 0.87,
	'400': 0.708,
	'500': 0.556,
	'600': 0.439,
	'700': 0.371,
	'800': 0.269,
	'900': 0.205,
	'950': 0.145
};

const CHROMA_FACTOR: Record<Step, number> = {
	'50': 0.1,
	'100': 0.2,
	'200': 0.4,
	'300': 0.6,
	'400': 0.85,
	'500': 1,
	'600': 1,
	'700': 0.95,
	'800': 0.85,
	'900': 0.7,
	'950': 0.5
};

export const MIN_CONTRAST = 4.5;
export const HOVER_SHIFT = 0.08;
export const HUE_THRESHOLD = 20;
export const MIN_CHROMA = 0.03;

export interface BrandSeed {
	$description?: string;
	primary: string;
	primaryDark?: string;
	accent?: string;
	accentDark?: string;
	neutral: { hue: number; chroma: number };
	semanticHueWaiver?: string;
}

/** Roles computed from the seed instead of referenced from a ramp. */
export const COMPUTED_ROLES = [
	'brand-solid',
	'brand-solid-hover',
	'brand-fg',
	'accent-solid',
	'accent-fg'
] as const;
export type ComputedRole = (typeof COMPUTED_ROLES)[number];
export type ComputedRoles = Record<ComputedRole, Oklch>;

/** A fixed (non-brand) color the seed hue is compared with. */
export interface ReferenceHue {
	role: string;
	color: string;
}

export interface DeriveContext {
	/** Light values of `danger-solid`, `warning-solid`, `success-solid`, `info-solid`. */
	status: ReferenceHue[];
	/** Light values of `chart-1` to `chart-6`. */
	chart: ReferenceHue[];
	/** Value of the `white` primitive. */
	white: string;
}

export interface DerivedBrand {
	name: string;
	ramps: { neutral: Ramp; primary: Ramp; accent: Ramp };
	computed: Record<Mode, ComputedRoles>;
	warnings: string[];
}

export class TokenBuildError extends Error {
	readonly problems: string[];

	constructor(problems: string[]) {
		super(`Design token build failed:\n${problems.map((p) => `  - ${p}`).join('\n')}`);
		this.name = 'TokenBuildError';
		this.problems = problems;
	}
}

const toOklch = converter('oklch');

const SEED_FIELDS = new Set([
	'$description',
	'primary',
	'primaryDark',
	'accent',
	'accentDark',
	'neutral',
	'semanticHueWaiver'
]);

function isRecord(value: unknown): value is Record<string, unknown> {
	return typeof value === 'object' && value !== null && !Array.isArray(value);
}

/** Parses a CSS color into oklch, or returns undefined when it is not a valid color. */
export function parseColor(value: unknown): Oklch | undefined {
	if (typeof value !== 'string') return undefined;
	const parsed = parse(value);
	return parsed ? toOklch(parsed) : undefined;
}

function mustParse(value: string): Oklch {
	const color = parseColor(value);
	if (!color) throw new TokenBuildError([`"${value}" is not a valid CSS color`]);
	return color;
}

/** Validates a seed file (check 3 of section 5.7). */
export function parseSeed(brand: string, raw: unknown): BrandSeed {
	const problems: string[] = [];
	if (!isRecord(raw)) throw new TokenBuildError([`brand "${brand}": seed must be a JSON object`]);

	for (const key of Object.keys(raw)) {
		if (!SEED_FIELDS.has(key)) problems.push(`brand "${brand}": unknown seed field "${key}"`);
	}
	for (const field of ['primary', 'primaryDark', 'accent', 'accentDark'] as const) {
		const value = raw[field];
		if (value === undefined) {
			if (field === 'primary')
				problems.push(`brand "${brand}": required field "primary" is missing`);
			continue;
		}
		if (!parseColor(value)) {
			problems.push(`brand "${brand}": field "${field}" is not a valid CSS color`);
		}
	}
	if (raw.accentDark !== undefined && raw.accent === undefined) {
		problems.push(`brand "${brand}": "accentDark" is set without "accent"`);
	}

	const neutral = raw.neutral;
	if (!isRecord(neutral)) {
		problems.push(`brand "${brand}": required field "neutral" ({ hue, chroma }) is missing`);
	} else {
		if (typeof neutral.hue !== 'number' || !Number.isFinite(neutral.hue)) {
			problems.push(`brand "${brand}": "neutral.hue" must be a number`);
		}
		if (
			typeof neutral.chroma !== 'number' ||
			!Number.isFinite(neutral.chroma) ||
			neutral.chroma < 0
		) {
			problems.push(`brand "${brand}": "neutral.chroma" must be a number of 0 or more`);
		}
	}
	for (const field of ['$description', 'semanticHueWaiver'] as const) {
		const value = raw[field];
		if (value !== undefined && (typeof value !== 'string' || value.trim() === '')) {
			problems.push(`brand "${brand}": "${field}" must be a non-empty string`);
		}
	}

	if (problems.length > 0) throw new TokenBuildError(problems);
	return raw as unknown as BrandSeed;
}

function round(value: number, digits: number): number {
	const rounded = Number(value.toFixed(digits));
	return Object.is(rounded, -0) ? 0 : rounded;
}

/** Formats an oklch color the way Tailwind writes its palette, e.g. `oklch(97% 0.014 254.604)`. */
export function formatOklch(color: Oklch): string {
	const l = round(color.l * 100, 3);
	const c = round(color.c, 4);
	const h = c === 0 ? 0 : round(color.h ?? 0, 3);
	const alpha = color.alpha !== undefined && color.alpha < 1 ? ` / ${round(color.alpha, 3)}` : '';
	return `oklch(${l}% ${c} ${h}${alpha})`;
}

function inGamut(color: Oklch): Oklch {
	return clampChroma<Oklch>(color, 'oklch');
}

/** Eleven oklch steps with the lightness table of section 5.6, clamped to the sRGB gamut. */
export function ramp(hue: number, chroma: number): Ramp {
	const entries = STEPS.map((step) => {
		const color: Oklch = {
			mode: 'oklch',
			l: LIGHTNESS[step],
			c: chroma * CHROMA_FACTOR[step],
			h: hue
		};
		return [step, inGamut(color)] as const;
	});
	return Object.fromEntries(entries) as Ramp;
}

function rampFrom(color: Oklch): Ramp {
	return ramp(color.h ?? 0, color.c);
}

/** Circular hue difference in degrees. */
export function hueDistance(a: number, b: number): number {
	const d = Math.abs(a - b) % 360;
	return Math.min(d, 360 - d);
}

export function contrast(a: Oklch, b: Oklch): number {
	return wcagContrast(a, b);
}

/** White or neutral.950, whichever contrasts more with `solid`. */
function pickForeground(solid: Oklch, white: Oklch, darkInk: Oklch): Oklch {
	return contrast(white, solid) >= contrast(darkInk, solid) ? white : darkInk;
}

/** Hover rule of section 5.6: shift lightness 0.08 toward the foreground, away when that fails 4.5:1. */
export function hoverOf(solid: Oklch, fg: Oklch): Oklch {
	const direction = fg.l >= solid.l ? 1 : -1;
	const shifted = (sign: number): Oklch =>
		inGamut({ ...solid, l: Math.min(1, Math.max(0, solid.l + sign * HOVER_SHIFT)) });
	const toward = shifted(direction);
	return contrast(fg, toward) >= MIN_CONTRAST ? toward : shifted(-direction);
}

interface SolidPair {
	solid: Oklch;
	fg: Oklch;
}

function solidPair(solid: Oklch, white: Oklch, darkInk: Oklch): SolidPair {
	return { solid, fg: pickForeground(solid, white, darkInk) };
}

function formatRatio(value: number): string {
	return `${value.toFixed(2)}:1`;
}

/**
 * Derives ramps and computed roles for one brand, then runs the checks of section 5.7.
 * Throws TokenBuildError on a failed check; chart-hue proximity only adds a warning.
 */
export function deriveBrand(name: string, seed: BrandSeed, context: DeriveContext): DerivedBrand {
	const white = mustParse(context.white);
	const primary = mustParse(seed.primary);
	const accent = seed.accent === undefined ? undefined : mustParse(seed.accent);

	const neutral = ramp(seed.neutral.hue, seed.neutral.chroma);
	const primaryRamp = rampFrom(primary);
	const accentRamp = accent ? rampFrom(accent) : primaryRamp;
	const darkInk = neutral['950'];

	const brandLight = solidPair(primary, white, darkInk);
	const brandDark = solidPair(
		seed.primaryDark === undefined ? primaryRamp['400'] : mustParse(seed.primaryDark),
		white,
		darkInk
	);
	const accentLight = accent ? solidPair(accent, white, darkInk) : brandLight;
	const accentDark = accent
		? solidPair(
				seed.accentDark === undefined ? accentRamp['400'] : mustParse(seed.accentDark),
				white,
				darkInk
			)
		: brandDark;

	const computedFor = (brand: SolidPair, second: SolidPair): ComputedRoles => ({
		'brand-solid': brand.solid,
		'brand-solid-hover': hoverOf(brand.solid, brand.fg),
		'brand-fg': brand.fg,
		'accent-solid': second.solid,
		'accent-fg': second.fg
	});
	const computed: Record<Mode, ComputedRoles> = {
		light: computedFor(brandLight, accentLight),
		dark: computedFor(brandDark, accentDark)
	};

	const problems: string[] = [];
	const warnings: string[] = [];

	// Check 1: contrast of the foreground on solid and hover, both modes.
	for (const mode of ['light', 'dark'] as const) {
		const roles = computed[mode];
		const pairs: [ComputedRole, ComputedRole][] = [
			['brand-fg', 'brand-solid'],
			['brand-fg', 'brand-solid-hover'],
			['accent-fg', 'accent-solid']
		];
		for (const [fgRole, bgRole] of pairs) {
			const ratio = contrast(roles[fgRole], roles[bgRole]);
			if (ratio < MIN_CONTRAST) {
				problems.push(
					`brand "${name}", mode ${mode}, role ${bgRole}: ${fgRole} contrast ${formatRatio(ratio)} is below ${MIN_CONTRAST}:1`
				);
			}
		}
	}

	// Check 2: brand hue too close to a status hue (error) or a chart hue (warning).
	const seedColors: [string, Oklch | undefined][] = [
		['primary', primary],
		['accent', accent]
	];
	for (const [field, color] of seedColors) {
		if (!color || color.c < MIN_CHROMA || color.h === undefined) continue;
		const hue = color.h;
		for (const [references, isError] of [
			[context.status, true],
			[context.chart, false]
		] as const) {
			for (const reference of references) {
				const other = mustParse(reference.color);
				if (other.c < MIN_CHROMA || other.h === undefined) continue;
				const distance = hueDistance(hue, other.h);
				if (distance >= HUE_THRESHOLD) continue;
				const message = `brand "${name}", field ${field}: hue ${round(hue, 1)} is ${round(distance, 1)}° from ${reference.role} (hue ${round(other.h, 1)}), closer than ${HUE_THRESHOLD}°`;
				if (!isError) warnings.push(message);
				else if (seed.semanticHueWaiver === undefined) {
					problems.push(`${message}; set "semanticHueWaiver" if this is intended`);
				}
			}
		}
	}

	if (problems.length > 0) throw new TokenBuildError(problems);
	return {
		name,
		ramps: { neutral, primary: primaryRamp, accent: accentRamp },
		computed,
		warnings
	};
}
