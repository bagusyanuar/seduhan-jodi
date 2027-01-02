import { describe, expect, it } from 'vitest';
import { profileSchema } from './profile.schema';

describe('profileSchema', () => {
	it('rejects empty string and whitespace-only string', () => {
		expect(profileSchema.safeParse({ name: '' }).success).toBe(false);
		expect(profileSchema.safeParse({ name: '   ' }).success).toBe(false);
	});

	it('accepts trimmed string up to 150 characters and rejects 151 characters', () => {
		const valid = profileSchema.safeParse({ name: `  ${'a'.repeat(150)}  ` });
		expect(valid.success).toBe(true);
		if (valid.success) {
			expect(valid.data.name).toHaveLength(150);
		}

		expect(profileSchema.safeParse({ name: 'a'.repeat(151) }).success).toBe(false);
	});
});
