// Bundles each OpenAPI file of api-spec/ into api-spec/.bundled/<path>.json
// (web-foundation.md section 8.3). One bundle per file, so components that a
// file references from common.yaml or shared.yaml are copied into it.
import { execFileSync } from 'node:child_process';
import { existsSync, readdirSync, rmSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const specDir = path.join(root, 'api-spec');
const modulesDir = path.join(specDir, 'modules');
const outDir = path.join(specDir, '.bundled');
const redocly = path.join(
	root,
	'node_modules',
	'.bin',
	process.platform === 'win32' ? 'redocly.cmd' : 'redocly'
);

/** @returns {string[]} */
function yamlFiles(dir) {
	if (!existsSync(dir)) return [];
	return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
		const full = path.join(dir, entry.name);
		if (entry.isDirectory()) return yamlFiles(full);
		return entry.isFile() && entry.name.endsWith('.yaml') ? [full] : [];
	});
}

const targets = [
	{ source: path.join(specDir, 'common.yaml'), name: 'common' },
	...yamlFiles(modulesDir)
		.sort()
		.map((source) => ({
			source,
			name: path
				.relative(modulesDir, source)
				.replace(/\.yaml$/, '')
				.split(path.sep)
				.join('/')
		}))
];

rmSync(outDir, { recursive: true, force: true });

let failed = 0;
for (const { source, name } of targets) {
	const output = path.join(outDir, `${name}.json`);
	try {
		execFileSync(redocly, ['bundle', source, '--ext', 'json', '-o', output], {
			cwd: root,
			stdio: ['ignore', 'ignore', 'pipe']
		});
		console.log(`bundled ${path.relative(root, source)} -> ${path.relative(root, output)}`);
	} catch (error) {
		failed += 1;
		const stderr = /** @type {{ stderr?: Buffer }} */ (error).stderr?.toString().trim();
		console.error(`failed to bundle ${path.relative(root, source)}${stderr ? `:\n${stderr}` : ''}`);
	}
}

if (failed > 0) {
	console.error(`${failed} of ${targets.length} spec files failed to bundle`);
	process.exit(1);
}
