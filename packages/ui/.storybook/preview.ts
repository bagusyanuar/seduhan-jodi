import { withThemeByDataAttribute } from '@storybook/addon-themes';
import type { Preview } from '@storybook/sveltekit';
import '../src/theme.css';

const preview: Preview = {
	tags: ['autodocs'],
	parameters: {
		// A11y violations fail the story test (docs/architecture/web-foundation.md section 6.6).
		a11y: { test: 'error' }
	},
	decorators: [
		withThemeByDataAttribute({
			themes: { Terang: 'light', Gelap: 'dark' },
			defaultTheme: 'Terang',
			attributeName: 'data-theme'
		})
	]
};

export default preview;
