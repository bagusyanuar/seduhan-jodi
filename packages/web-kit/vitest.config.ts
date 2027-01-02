import { sveltekit } from '@sveltejs/kit/vite';
import { svelte, vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import { playwright } from '@vitest/browser-playwright';
import Icons from 'unplugin-icons/vite';
import { defineConfig } from 'vitest/config';

/** A fresh object per project: Vitest names each browser instance after its project. */
const browser = () => ({
	enabled: true,
	headless: true,
	provider: playwright(),
	instances: [{ browser: 'chromium' as const }]
});

export default defineConfig({
	test: {
		expect: { requireAssertions: true },
		projects: [
			{
				plugins: [
					sveltekit({
						preprocess: vitePreprocess()
					})
				],
				test: {
					name: 'server',
					environment: 'node',
					include: ['src/**/*.{spec,test}.ts'],
					exclude: ['src/**/*.svelte.spec.ts']
				}
			},
			{
				plugins: [
					tailwindcss(),
					svelte({ preprocess: vitePreprocess() }),
					Icons({ compiler: 'svelte' })
				],
				test: {
					name: 'client',
					include: ['src/**/*.svelte.spec.ts'],
					browser: browser()
				},
				optimizeDeps: {
					include: [
						'@seduhan/ui > @internationalized/date',
						'@seduhan/web-core > axios',
						'@seduhan/web-core > zod',
						'@seduhan/ui > class-variance-authority',
						'@seduhan/ui > clsx',
						'@seduhan/ui > tailwind-merge'
					],
					exclude: [
						'@seduhan/ui',
						'@seduhan/web-core',
						'bits-ui',
						'runed',
						'@tanstack/svelte-query',
						'@tanstack/svelte-table',
						'@tanstack/svelte-store'
					]
				}
			}
		]
	}
});
