import { readFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { wcagContrast } from 'culori';
import { beforeAll, describe, expect, it } from 'vitest';
import { loadSources } from './sources.ts';
import { TokenBuildError } from './derive.ts';
import {
	GENERATED_HEADER,
	buildTokens,
	checkStatusContrast,
	type TokenSources,
	type TokensJson
} from './tokens.ts';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const generatedCss = join(root, '../ui/src/theme.generated.css');

/** Every color role of svelte-tailwind.md section 2 and web-foundation.md section 5.3. */
const ROLES = [
	'canvas',
	'surface',
	'surface-subtle',
	'surface-muted',
	'surface-raised',
	'surface-overlay',
	'ink',
	'ink-muted',
	'ink-subtle',
	'ink-disabled',
	'ink-inverse',
	'line',
	'line-subtle',
	'line-strong',
	'brand-solid',
	'brand-solid-hover',
	'brand-fg',
	'brand-surface',
	'brand-line',
	'accent-solid',
	'accent-fg',
	'accent-surface',
	'accent-line',
	...['danger', 'success', 'warning', 'info'].flatMap((tone) =>
		['solid', 'fg', 'surface', 'line', 'text'].map((part) => `${tone}-${part}`)
	),
	'sidebar',
	'sidebar-active',
	'overlay',
	'focus-ring',
	'chart-1',
	'chart-2',
	'chart-3',
	'chart-4',
	'chart-5',
	'chart-6'
];

/** Density tokens of svelte-tailwind.md section 3. */
const SPACING = ['tight', 'cozy', 'loose', 'control-x', 'control-y', 'compact', 'surface'];

let sources: TokenSources;
let css: string;

beforeAll(async () => {
	sources = await loadSources(root);
	css = await readFile(generatedCss, 'utf8');
});

describe('semantic sources', () => {
	it.each(['light', 'dark'] as const)('%s.json defines exactly every color role', (mode) => {
		expect(Object.keys(sources.semantic[mode].role).sort()).toEqual([...ROLES].sort());
	});
});

describe('theme.generated.css', () => {
	it('starts with the do-not-edit header', () => {
		expect(css.startsWith(GENERATED_HEADER)).toBe(true);
	});

	it('resets the Tailwind palette and has a dark block', () => {
		expect(css).toContain('@theme static {\n\t--color-*: initial;');
		expect(css).toContain("[data-theme='dark'] {");
		expect(css).not.toContain('@theme inline');
		expect(css).not.toContain('@layer');
	});

	it('defines every density token and every color role in light and dark', () => {
		for (const name of SPACING) expect(css).toContain(`--spacing-${name}: `);
		const [light, dark] = css.split("[data-theme='dark']");
		for (const role of ROLES) {
			expect(light).toContain(`--color-${role}: `);
			expect(dark).toContain(`--color-${role}: `);
		}
	});

	it('does not expose primitives or ramps as variables', () => {
		expect(css).not.toMatch(/--color-(neutral|primary|accent|red|green|amber|blue)-\d/);
		expect(css).not.toContain('var(');
	});

	it('keeps every <tone>-text at 4.5:1 on its surface, surface, and canvas', async () => {
		const { json } = await buildTokens(sources);
		for (const [brand, modes] of Object.entries(json.brands)) {
			for (const [mode, roles] of Object.entries(modes)) {
				for (const tone of ['danger', 'success', 'warning', 'info']) {
					const text = roles[`${tone}-text`]!;
					for (const background of [`${tone}-surface`, 'surface', 'canvas']) {
						const ratio = wcagContrast(text, roles[background]!);
						expect(ratio, `${brand} ${mode} ${tone}-text on ${background}`).toBeGreaterThanOrEqual(
							4.5
						);
					}
				}
			}
		}
	});

	it('keeps every <tone>-fg at 4.5:1 on its <tone>-solid', async () => {
		const { json } = await buildTokens(sources);
		expect(checkStatusContrast(json)).toEqual([]);
	});

	it('matches a fresh build of the sources', async () => {
		expect((await buildTokens(sources)).css).toBe(css);
	});
});

describe('checkStatusContrast', () => {
	const roles = (dangerSolid: string): Record<string, string> => ({
		...Object.fromEntries(
			['success', 'warning', 'info'].flatMap((tone) => [
				[`${tone}-solid`, 'oklch(40% 0 0)'],
				[`${tone}-fg`, 'oklch(100% 0 0)']
			])
		),
		'danger-solid': dangerSolid,
		'danger-fg': 'oklch(100% 0 0)'
	});

	it('reports a status fill whose foreground is below 4.5:1, naming brand, mode, and role', () => {
		const json: TokensJson = {
			brands: {
				test: { light: roles('oklch(40% 0 0)'), dark: roles('oklch(63.7% 0.237 25.331)') }
			},
			scale: {}
		};
		const problems = checkStatusContrast(json);
		expect(problems).toHaveLength(1);
		expect(problems[0]).toContain('brand "test", mode dark, role danger-solid');
		expect(problems[0]).toContain('below 4.5:1');
	});

	it('reports a missing role instead of skipping it', () => {
		const light = roles('oklch(40% 0 0)');
		delete light['info-fg'];
		const json: TokensJson = {
			brands: { test: { light, dark: roles('oklch(40% 0 0)') } },
			scale: {}
		};
		expect(checkStatusContrast(json)).toEqual([
			'brand "test", mode light: info-fg or info-solid is missing'
		]);
	});

	it('fails the build when a status fill is below 4.5:1', async () => {
		const semantic = structuredClone(sources.semantic);
		const role = semantic.light.role['danger-solid'] as { $value: string };
		role.$value = '{red.300}';
		const error = await buildTokens({ ...sources, semantic }).catch((caught: unknown) => caught);
		expect(error).toBeInstanceOf(TokenBuildError);
		expect((error as TokenBuildError).problems).toEqual([
			expect.stringContaining('mode light, role danger-solid: danger-fg contrast')
		]);
	});
});
