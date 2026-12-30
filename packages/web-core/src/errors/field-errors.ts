export interface UnmatchedFieldError {
	key: string;
	messages: string[];
}

function snakeSegmentToCamel(segment: string): string {
	if (!segment.includes('_')) {
		return segment;
	}
	return segment.replace(/_+([a-zA-Z0-9])/g, (_, ch: string) => ch.toUpperCase());
}

function convertPathToCamel(rawPath: string): string {
	return rawPath.split('.').map(snakeSegmentToCamel).join('.');
}

export function toFieldErrors(
	fieldErrors: Record<string, string[]>,
	knownKeys: readonly string[],
	keyMap?: Record<string, string>
): { fields: Record<string, string[]>; unmatched: UnmatchedFieldError[] } {
	const knownSet = new Set(knownKeys);
	const fields: Record<string, string[]> = {};
	const unmatchedMap = new Map<string, string[]>();

	for (const [rawKey, messages] of Object.entries(fieldErrors)) {
		if (messages.length === 0) continue;

		const mappedKey =
			(keyMap && Object.hasOwn(keyMap, rawKey) ? keyMap[rawKey] : undefined) ??
			convertPathToCamel(rawKey);
		const firstSegment = mappedKey.split('.')[0] ?? mappedKey;

		if (knownSet.has(mappedKey) || knownSet.has(firstSegment)) {
			const existing = fields[mappedKey];
			fields[mappedKey] = existing ? [...existing, ...messages] : [...messages];
		} else {
			const existing = unmatchedMap.get(mappedKey);
			unmatchedMap.set(mappedKey, existing ? [...existing, ...messages] : [...messages]);
		}
	}

	const unmatched: UnmatchedFieldError[] = [];
	for (const [key, messages] of unmatchedMap.entries()) {
		unmatched.push({ key, messages });
	}

	return { fields, unmatched };
}
