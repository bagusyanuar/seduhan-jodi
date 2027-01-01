import js from '@eslint/js';
import prettier from 'eslint-config-prettier';
import svelte from 'eslint-plugin-svelte';
import globals from 'globals';
import tseslint from 'typescript-eslint';

/** Headless UI libraries that only `@seduhan/ui` may import (svelte-architecture.md section 6). */
const HEADLESS_UI_LIBRARIES = ['bits-ui', '@tanstack/svelte-table', '@tanstack/table-core'];

/** @type {import('eslint').Linter.Config} */
const headlessUiRestriction = {
	rules: {
		'no-restricted-imports': [
			'error',
			{
				patterns: [
					{
						group: HEADLESS_UI_LIBRARIES.flatMap((name) => [name, `${name}/*`]),
						message:
							'Import the component, helper, or type from @seduhan/ui. If it is missing, add it to packages/ui.'
					}
				]
			}
		]
	}
};

/**
 * Shared ESLint flat config factory for Seduhan Jodi web packages.
 * @param {object} [options]
 * @param {boolean} [options.svelte] - Enable Svelte linting rules
 * @param {unknown} [options.svelteConfig] - SvelteKit / Svelte config object
 * @param {string} [options.tsconfigRootDir] - Root directory for projectService (defaults to cwd)
 * @param {string[]} [options.ignores] - Additional ignore globs
 * @param {boolean} [options.allowHeadlessUi] - Allow importing the headless UI libraries; only `packages/ui` sets this
 */
export function createConfig(options = {}) {
	const {
		svelte: useSvelte = false,
		svelteConfig,
		tsconfigRootDir = process.cwd(),
		ignores = [],
		allowHeadlessUi = false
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
		...(allowHeadlessUi ? [] : [headlessUiRestriction]),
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
