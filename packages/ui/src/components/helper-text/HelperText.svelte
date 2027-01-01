<script module lang="ts">
	export type { HelperTextProps, HelperTextTone } from './helper-text.types';
</script>

<script lang="ts">
	import { cn } from '../../utils/cn';
	import type { HelperTextProps } from './helper-text.types';

	let {
		id,
		tone = 'muted',
		live = true,
		messages,
		class: className,
		children,
		...rest
	}: HelperTextProps = $props();

	const normalizedMessages = $derived(
		(messages === undefined ? [] : Array.isArray(messages) ? messages : [messages]).filter(
			(message) => message !== ''
		)
	);
</script>

{#if tone === 'danger'}
	{#if normalizedMessages.length > 0}
		<div
			{id}
			role={live ? 'alert' : undefined}
			class={cn('text-danger-text flex flex-col text-sm', className)}
			{...rest}
		>
			{#each normalizedMessages as message, index (index)}
				<p>{message}</p>
			{/each}
		</div>
	{/if}
{:else}
	<p {id} class={cn('text-ink-muted text-sm', className)} {...rest}>
		{@render children?.()}
	</p>
{/if}
