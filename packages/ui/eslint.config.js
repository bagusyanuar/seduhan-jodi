import { createConfig } from '@seduhan/config/eslint';
import svelteConfig from './svelte.config.js';

export default createConfig({
	svelte: true,
	svelteConfig,
	tsconfigRootDir: import.meta.dirname,
	allowHeadlessUi: true
});
