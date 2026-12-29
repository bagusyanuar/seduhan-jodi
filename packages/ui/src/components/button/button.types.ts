import type { Snippet } from 'svelte';
import type { HTMLAnchorAttributes, HTMLButtonAttributes } from 'svelte/elements';
import type { ButtonSize, ButtonVariant } from './button.variants';

type ButtonOwnProps = {
	variant?: ButtonVariant;
	size?: ButtonSize;
	/** Disables the button, sets `aria-busy`, and shows a spinner left of the label. */
	isLoading?: boolean;
	/** Replaces the default spinner while `isLoading`. */
	loading?: Snippet;
	children?: Snippet;
};

/** A `<button>` by default; a link when `href` is given. */
export type ButtonProps =
	| (ButtonOwnProps & Omit<HTMLButtonAttributes, 'children'> & { href?: undefined })
	| (ButtonOwnProps &
			Omit<HTMLAnchorAttributes, 'children'> & { href: string; disabled?: boolean });
