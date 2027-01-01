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
					},
					optimizeDeps: {
						include: [
							'@seduhan/web-core > axios',
							'@seduhan/ui > class-variance-authority',
							'@seduhan/ui > clsx',
							'@seduhan/ui > tailwind-merge'
						]
					}
				},
				{
					extends: true,
					test: {
						name: 'contract',
						environment: 'node',
						include: ['src/**/*.contract.spec.ts']
					}
				}
			]
		}
	})
);
