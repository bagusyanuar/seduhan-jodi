<script module lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';
	import type { BadgeTone } from './badge.variants';

	export type BadgeProps = Omit<HTMLAttributes<HTMLSpanElement>, 'children'> & {
		tone?: BadgeTone;
		children?: Snippet;
	};
</script>

<script lang="ts">
	import { cn } from '../../utils/cn';
	import { badgeVariants } from './badge.variants';

	let { tone, class: className, children, ...rest }: BadgeProps = $props();
</script>

<span class={cn(badgeVariants({ tone }), className)} {...rest}>
	{@render children?.()}
</span>
