import { storybookTest } from '@storybook/addon-vitest/vitest-plugin';
import { playwright } from '@vitest/browser-playwright';
import { defineConfig, mergeConfig } from 'vitest/config';
import viteConfig from './vite.config.ts';

/** A fresh object per project: Vitest names each browser instance after its project. */
const browser = () => ({
	enabled: true,
	headless: true,
	provider: playwright(),
	instances: [{ browser: 'chromium' as const }]
});

export default mergeConfig(
	viteConfig,
	defineConfig({
		test: {
			testTimeout: 30_000,
			expect: { requireAssertions: true },
			projects: [
				{
					extends: true,
					test: {
						name: 'server',
						environment: 'node',
						include: ['src/**/*.{spec,test}.ts'],
						exclude: ['src/**/*.svelte.spec.ts', 'src/**/*.contract.spec.ts']
					}
				},
				{
					extends: true,
					test: {
						name: 'client',
						include: ['src/**/*.svelte.spec.ts'],
						browser: browser()
					}
				},
				{
					extends: true,
					plugins: [storybookTest({ configDir: '.storybook' })],
					test: {
						name: 'storybook',
						browser: browser()
					}
				}
			]
		}
	})
);
