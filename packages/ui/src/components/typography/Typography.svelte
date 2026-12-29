<script module lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';
	import type { TypographyVariant } from './typography.variants';

	export type TypographyProps = Omit<HTMLAttributes<HTMLElement>, 'children'> & {
		as?: 'h1' | 'h2' | 'h3' | 'p' | 'span';
		variant: TypographyVariant;
		children?: Snippet;
	};
</script>

<script lang="ts">
	import { cn } from '../../utils/cn';
	import { DEFAULT_ELEMENT, typographyVariants } from './typography.variants';

	let { as, variant, class: className, children, ...rest }: TypographyProps = $props();
</script>

<svelte:element
	this={as ?? DEFAULT_ELEMENT[variant]}
	class={cn(typographyVariants({ variant }), className)}
	{...rest}
>
	{@render children?.()}
</svelte:element>
