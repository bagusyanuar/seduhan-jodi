import { svelte } from '@sveltejs/vite-plugin-svelte';
import tailwindcss from '@tailwindcss/vite';
import Icons from 'unplugin-icons/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [tailwindcss(), svelte(), Icons({ compiler: 'svelte' })],
	optimizeDeps: {
		// Every dependency that ships Svelte components or runes goes here
		// (svelte-best-practices.md section 7), e.g. bits-ui once it is added.
		exclude: ['bits-ui']
	}
});
