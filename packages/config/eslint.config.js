import js from '@eslint/js';
import prettier from 'eslint-config-prettier';
import svelte from 'eslint-plugin-svelte';
import globals from 'globals';
import tseslint from 'typescript-eslint';

/**
 * Shared ESLint flat config factory for Seduhan Jodi web packages.
 * @param {object} [options]
 * @param {boolean} [options.svelte] - Enable Svelte linting rules
 * @param {unknown} [options.svelteConfig] - SvelteKit / Svelte config object
 * @param {string} [options.tsconfigRootDir] - Root directory for projectService (defaults to cwd)
 * @param {string[]} [options.ignores] - Additional ignore globs
 */
export function createConfig(options = {}) {
	const {
		svelte: useSvelte = false,
		svelteConfig,
		tsconfigRootDir = process.cwd(),
		ignores = []
	} = options;

	return tseslint.config(
		{
			ignores: [
				'.svelte-kit/**',
				'build/**',
				'dist/**',
				'node_modules/**',
				'storybook-static/**',
				...ignores
			]
		},
		js.configs.recommended,
		...tseslint.configs.recommendedTypeChecked,
		{
			languageOptions: {
				globals: {
					...globals.browser,
					...globals.node
				},
				parserOptions: {
					projectService: true,
					tsconfigRootDir,
					...(useSvelte ? { extraFileExtensions: ['.svelte'] } : {})
				}
			},
			rules: {
				'@typescript-eslint/no-explicit-any': 'error',
				'@typescript-eslint/no-unused-vars': [
					'error',
					{
						argsIgnorePattern: '^_',
						varsIgnorePattern: '^_'
					}
				]
			}
		},
		...(useSvelte
			? [
					...svelte.configs['flat/recommended'],
					{
						files: ['**/*.svelte', '**/*.svelte.ts', '**/*.svelte.js'],
						languageOptions: {
							parserOptions: {
								extraFileExtensions: ['.svelte'],
								parser: tseslint.parser,
								projectService: true,
								tsconfigRootDir,
								...(svelteConfig ? { svelteConfig } : {})
							}
						}
					}
				]
			: []),
		{
			files: ['**/*.js', '**/*.cjs'],
			...tseslint.configs.disableTypeChecked
		},
		prettier
	);
}

export default createConfig();
