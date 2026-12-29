<script module lang="ts">
	export type { ButtonProps } from './button.types';
</script>

<script lang="ts">
	import type { HTMLAnchorAttributes, HTMLButtonAttributes } from 'svelte/elements';
	import { cn } from '../../utils/cn';
	import type { ButtonProps } from './button.types';
	import { Spinner } from '../spinner';
	import { buttonVariants } from './button.variants';

	let {
		variant,
		size,
		isLoading = false,
		loading,
		href,
		disabled,
		class: className,
		children,
		...rest
	}: ButtonProps = $props();

	const classes = $derived(cn(buttonVariants({ variant, size }), className));
	const inactive = $derived(Boolean(disabled) || isLoading);
</script>

{#snippet content()}
	{#if isLoading}
		{#if loading}
			{@render loading()}
		{:else}
			<Spinner size="sm" />
		{/if}
	{/if}
	{@render children?.()}
{/snippet}

{#if href !== undefined}
	<!-- The caller owns the URL (an app route already resolved, or an external link). -->
	<!-- eslint-disable svelte/no-navigation-without-resolve -->
	<a
		href={inactive ? undefined : href}
		class={classes}
		aria-disabled={inactive || undefined}
		aria-busy={isLoading || undefined}
		tabindex={inactive ? -1 : undefined}
		{...rest as HTMLAnchorAttributes}
	>
		{@render content()}
	</a>
	<!-- eslint-enable svelte/no-navigation-without-resolve -->
{:else}
	<button
		type="button"
		class={classes}
		disabled={inactive}
		aria-busy={isLoading || undefined}
		{...rest as HTMLButtonAttributes}
	>
		{@render content()}
	</button>
{/if}
