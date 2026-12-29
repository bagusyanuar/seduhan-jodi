import { readFile, readdir } from 'node:fs/promises';
import { basename, join } from 'node:path';
import type { TokenSources } from './tokens.ts';

/** Brand whose roles go in the `@theme` and `[data-theme='dark']` blocks. */
export const DEFAULT_BRAND = 'warehouse';

async function readJson(path: string): Promise<unknown> {
	return JSON.parse(await readFile(path, 'utf8')) as unknown;
}

/** Reads every token source of the package rooted at `root`. */
export async function loadSources(root: string): Promise<TokenSources> {
	const brandsDir = join(root, 'tokens/brands');
	const brandFiles = (await readdir(brandsDir)).filter((file) => file.endsWith('.json')).sort();
	const seeds: Record<string, unknown> = {};
	for (const file of brandFiles) {
		seeds[basename(file, '.json')] = await readJson(join(brandsDir, file));
	}
	const semantic = (mode: string) =>
		readJson(join(root, `tokens/semantic/${mode}.json`)) as Promise<
			TokenSources['semantic']['light']
		>;
	return {
		primitives: (await readJson(
			join(root, 'tokens/primitive/color.json')
		)) as TokenSources['primitives'],
		semantic: { light: await semantic('light'), dark: await semantic('dark') },
		scale: (await readJson(join(root, 'tokens/scale.json'))) as TokenSources['scale'],
		seeds,
		defaultBrand: DEFAULT_BRAND
	};
}
