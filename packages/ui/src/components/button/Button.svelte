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
	<!-- Caller attributes first: the component's own state attributes must win. -->
	<a
		{...rest as HTMLAnchorAttributes}
		href={inactive ? undefined : href}
		class={classes}
		aria-disabled={inactive || undefined}
		aria-busy={isLoading || undefined}
		tabindex={inactive ? -1 : (rest as HTMLAnchorAttributes).tabindex}
	>
		{@render content()}
	</a>
	<!-- eslint-enable svelte/no-navigation-without-resolve -->
{:else}
	<!-- `type` defaults to button and may be overridden; the state attributes may not. -->
	<button
		type="button"
		{...rest as HTMLButtonAttributes}
		class={classes}
		disabled={inactive}
		aria-busy={isLoading || undefined}
	>
		{@render content()}
	</button>
{/if}
