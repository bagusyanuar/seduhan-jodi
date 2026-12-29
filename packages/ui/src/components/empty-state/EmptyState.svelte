<script module lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';

	/** For empty and error states. The border is solid, never dashed (design-system.md section 1). */
	export type EmptyStateProps = Omit<HTMLAttributes<HTMLDivElement>, 'children' | 'title'> & {
		title?: string;
		description?: Snippet;
		icon?: Snippet;
		action?: Snippet;
	};
</script>

<script lang="ts">
	import { cn } from '../../utils/cn';

	let { title, description, icon, action, class: className, ...rest }: EmptyStateProps = $props();
</script>

<div
	class={cn(
		'gap-cozy border-line bg-surface-subtle p-surface flex flex-col items-center rounded-lg border text-center',
		className
	)}
	{...rest}
>
	{#if icon}
		<div
			class="bg-accent-surface text-accent-solid flex size-10 items-center justify-center rounded-full"
		>
			{@render icon()}
		</div>
	{/if}
	{#if title}
		<p class="text-ink text-base font-medium">{title}</p>
	{/if}
	{#if description}
		<div class="text-ink-muted max-w-prose text-sm">{@render description()}</div>
	{/if}
	{#if action}
		<div class="mt-tight gap-cozy flex items-center">{@render action()}</div>
	{/if}
</div>
