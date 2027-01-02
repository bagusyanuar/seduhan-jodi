import { describe, expect, it } from 'vitest';
import { describeUserAgent } from './user-agent';

describe('describeUserAgent', () => {
	it('identifies Edge without matching Chrome or Safari', () => {
		expect(
			describeUserAgent(
				'Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 Edg/131.0.0.0'
			)
		).toBe('Edge di Windows');
	});

	it('identifies Opera without matching Chrome or Safari', () => {
		expect(
			describeUserAgent(
				'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36 OPR/115.0.0.0'
			)
		).toBe('Opera di macOS');
	});

	it('identifies Chrome without matching Safari', () => {
		expect(
			describeUserAgent(
				'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36'
			)
		).toBe('Chrome di Linux');
	});

	it('identifies iPhone as iOS without matching macOS', () => {
		expect(
			describeUserAgent(
				'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1'
			)
		).toBe('Safari di iOS');
	});

	it('identifies Android without matching Linux', () => {
		expect(
			describeUserAgent(
				'Mozilla/5.0 (Linux; Android 14; Pixel Tablet) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36'
			)
		).toBe('Chrome di Android');
	});

	it('identifies Firefox on iOS and desktop', () => {
		expect(
			describeUserAgent(
				'Mozilla/5.0 (iPad; CPU OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) FxiOS/131.0 Mobile/15E148 Safari/605.1.15'
			)
		).toBe('Firefox di iOS');
		expect(
			describeUserAgent(
				'Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:132.0) Gecko/20100101 Firefox/132.0'
			)
		).toBe('Firefox di Windows');
	});

	it('handles browser-only, system-only, unknown, and null user agents', () => {
		expect(describeUserAgent('Chrome/131.0.0.0')).toBe('Chrome');
		expect(describeUserAgent('CustomApp/1.0 (Android)')).toBe('Android');
		expect(describeUserAgent('curl/8.7.1')).toBe('Perangkat tidak dikenal');
		expect(describeUserAgent(null)).toBe('Perangkat tidak dikenal');
	});
});
