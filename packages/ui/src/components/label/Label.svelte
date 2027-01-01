<script module lang="ts">
	export type { LabelElement, LabelProps } from './label.types';
</script>

<script lang="ts">
	import { cn } from '../../utils/cn';
	import type { LabelProps } from './label.types';

	let {
		for: htmlFor,
		id,
		required = false,
		as = 'label',
		class: className,
		children,
		...rest
	}: LabelProps = $props();

	const classes = $derived(cn('text-ink text-sm font-medium', className));
</script>

{#snippet content()}
	{@render children?.()}
	{#if required}
		<span class="text-danger-text" aria-hidden="true">*</span>
	{/if}
{/snippet}

{#if as === 'legend'}
	<legend {id} class={classes} {...rest}>
		{@render content()}
	</legend>
{:else if as === 'span'}
	<span {id} class={classes} {...rest}>
		{@render content()}
	</span>
{:else}
	<label for={htmlFor} {id} class={classes} {...rest}>
		{@render content()}
	</label>
{/if}
