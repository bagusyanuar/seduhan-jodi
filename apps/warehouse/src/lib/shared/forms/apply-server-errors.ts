import { toFieldErrors, ValidationError } from '@seduhan/web-core';
import { setError, type SuperValidated } from 'sveltekit-superforms';

export interface ApplyServerErrorsOptions {
	/** Raw API path to form key, for paths that do not follow the snake_case to camelCase rule. */
	keyMap?: Record<string, string>;
	/** Form key to the label shown on screen, used for messages that no field can hold. */
	labels?: Record<string, string>;
}

function isArrayAtPath(data: unknown, path: string): boolean {
	let current: unknown = data;
	for (const segment of path.split('.')) {
		if (current === null || typeof current !== 'object') return false;
		current = (current as Record<string, unknown>)[segment];
	}
	return Array.isArray(current);
}

/**
 * `items.0.unitPrice` (toFieldErrors) to `items[0].unitPrice` (superforms). Array-level errors
 * go to `items._errors`, which is where superforms stores them for `$errors.items?._errors`.
 */
function toSuperformsPath(path: string, data: Record<string, unknown>): string {
	const superPath = path.replace(/\.(\d+)(?=\.|$)/g, '[$1]');
	return isArrayAtPath(data, path) ? `${superPath}._errors` : superPath;
}

/**
 * Puts the field errors of a validation error on the form and returns what no field can show as
 * "Label: pesan" lines, for the caller to join into the form `message` with "; " (section 7.1 of
 * docs/architecture/web-foundation.md). Any other error returns an empty list: its message is the
 * caller's to show. It lives in the app because `@seduhan/web-core` must not import superforms.
 */
export function applyServerErrors<T extends Record<string, unknown>>(
	form: SuperValidated<T>,
	error: unknown,
	options: ApplyServerErrorsOptions = {}
): string[] {
	if (!(error instanceof ValidationError)) return [];

	const { fields, unmatched } = toFieldErrors(
		error.fieldErrors,
		Object.keys(form.data),
		options.keyMap
	);
	for (const [path, messages] of Object.entries(fields)) {
		// The path comes from the server and only names a key that exists in the form data.
		setError(
			form as SuperValidated<Record<string, unknown>>,
			toSuperformsPath(path, form.data) as never,
			messages
		);
	}

	const labels = options.labels ?? {};
	return unmatched.map(
		(entry) => `${labels[entry.key] ?? entry.key}: ${entry.messages.join(', ')}`
	);
}
