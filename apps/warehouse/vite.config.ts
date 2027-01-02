import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import Icons from 'unplugin-icons/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [
		tailwindcss(),
		// SvelteKit 3 reads its configuration here; a svelte.config.js is rejected.
		sveltekit({
			preprocess: vitePreprocess(),
			// SPA: every route falls back to index.html, the app never renders on a server (ADR-0006).
			adapter: adapter({ fallback: 'index.html' }),
			// Deprecated in SvelteKit 3 (subpath imports replace it) but the contract, the rules, and the
			// plans of the other tasks all say `$lib` and `$features`: migrate in one separate change.
			alias: { $lib: 'src/lib', $features: 'src/features' }
		}),
		Icons({ compiler: 'svelte' })
	],
	optimizeDeps: {
		// `@seduhan/ui` is excluded below, so Vite must pre-bundle its CJS/ESM dependency up front
		// rather than discovering it mid-test and reloading the page.
		include: ['@seduhan/ui > @internationalized/date'],
		// Every dependency that ships Svelte components or runes goes here
		// (svelte-best-practices.md section 7).
		exclude: [
			'@seduhan/ui',
			'@seduhan/web-core',
			'@seduhan/web-kit',
			'bits-ui',
			'@tanstack/svelte-table',
			'@tanstack/svelte-store',
			'@tanstack/svelte-query',
			'sveltekit-superforms'
		]
	}
});
