import { svelte } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import Icons from 'unplugin-icons/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [tailwindcss(), svelte(), Icons({ compiler: 'svelte' })],
	optimizeDeps: {
		// Every dependency that ships Svelte components or runes goes here
		// (svelte-best-practices.md section 7). @tanstack/svelte-store is a dependency of
		// @tanstack/svelte-table that holds the table state in runes.
		exclude: ['bits-ui', '@tanstack/svelte-table', '@tanstack/svelte-store']
	}
});
