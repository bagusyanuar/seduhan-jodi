import { defineConfig } from 'vitest/config';

export default defineConfig({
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
					name: 'contract',
					environment: 'node',
					include: ['src/**/*.contract.spec.ts']
				}
			}
		]
	}
});
