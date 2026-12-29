import { mkdir, writeFile } from 'node:fs/promises';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { TokenBuildError } from './src/derive.ts';
import { loadSources } from './src/sources.ts';
import { buildTokens } from './src/tokens.ts';

const root = dirname(fileURLToPath(import.meta.url));
const cssOut = join(root, '../ui/src/theme.generated.css');
const jsonOut = join(root, 'dist/tokens.json');

try {
	const result = await buildTokens(await loadSources(root));
	for (const warning of result.warnings) console.warn(`warning: ${warning}`);
	await writeFile(cssOut, result.css);
	await mkdir(dirname(jsonOut), { recursive: true });
	await writeFile(jsonOut, JSON.stringify(result.json, null, '\t') + '\n');
	console.log('Wrote packages/ui/src/theme.generated.css and dist/tokens.json');
} catch (error) {
	if (error instanceof TokenBuildError) {
		console.error(error.message);
		process.exitCode = 1;
	} else {
		throw error;
	}
}
