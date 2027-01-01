function isCountedChar(ch: string): boolean {
	return (ch >= '0' && ch <= '9') || ch === '-';
}

/** Counts digits (with a leading minus counted as the first digit) before `caret`. */
export function countDigitsBefore(text: string, caret: number): number {
	const limit = Math.max(0, Math.min(caret, text.length));
	let count = 0;
	for (let i = 0; i < limit; i++) {
		if (isCountedChar(text[i]!)) {
			count++;
		}
	}
	return count;
}

/** Returns the caret index immediately after `digits` counted characters in `text`. */
export function caretAfterDigits(text: string, digits: number): number {
	if (digits <= 0) return 0;
	let seen = 0;
	for (let i = 0; i < text.length; i++) {
		if (isCountedChar(text[i]!)) {
			seen++;
			if (seen === digits) {
				return i + 1;
			}
		}
	}
	return text.length;
}

/**
 * Computes the next raw text and target digit count when Backspace/Delete is pressed
 * right next to a thousand separator `.`, or returns `null` to let the browser handle it.
 */
export function deleteAcrossSeparator(
	text: string,
	selectionStart: number,
	selectionEnd: number,
	inputType: string
): { nextRaw: string; digitsBefore: number } | null {
	if (selectionStart !== selectionEnd) return null;

	if (
		inputType === 'deleteContentBackward' &&
		selectionStart > 0 &&
		text[selectionStart - 1] === '.'
	) {
		if (selectionStart < 2) return null;
		const deleteAt = selectionStart - 2;
		return {
			nextRaw: text.slice(0, deleteAt) + text.slice(deleteAt + 1),
			digitsBefore: countDigitsBefore(text, deleteAt)
		};
	}

	if (
		inputType === 'deleteContentForward' &&
		selectionStart < text.length &&
		text[selectionStart] === '.'
	) {
		if (selectionStart + 1 >= text.length) return null;
		const deleteAt = selectionStart + 1;
		return {
			nextRaw: text.slice(0, deleteAt) + text.slice(deleteAt + 1),
			digitsBefore: countDigitsBefore(text, selectionStart)
		};
	}

	return null;
}

/** Extracts plain text from a `beforeinput` paste/drop event. */
export function getBeforeInputText(event: InputEvent): string {
	return event.dataTransfer?.getData('text/plain') ?? event.data ?? '';
}
