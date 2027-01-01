<script module lang="ts">
	export type { CollapsibleProps } from './collapsible.types';
</script>

<script lang="ts">
	import { Collapsible as CollapsiblePrimitive } from 'bits-ui';
	import IconChevronDown from '~icons/lucide/chevron-down';
	import { cn } from '../../utils/cn';
	import { DISABLED_STATE, FOCUS_RING } from '../../utils/interactive';
	import type { CollapsibleProps } from './collapsible.types';

	let {
		open = $bindable(false),
		onOpenChange,
		title,
		description,
		disabled = false,
		children,
		class: className,
		...rest
	}: CollapsibleProps = $props();
</script>

<CollapsiblePrimitive.Root
	{...rest}
	bind:open
	{onOpenChange}
	{disabled}
	class={cn('flex flex-col', className)}
>
	<CollapsiblePrimitive.Trigger
		class={cn(
			'gap-cozy py-control-y flex w-full cursor-pointer items-center justify-between rounded-md text-left transition-colors',
			FOCUS_RING,
			DISABLED_STATE
		)}
	>
		<span class="flex min-w-0 flex-col gap-0.5">
			<span class="text-ink text-sm font-medium">{title}</span>
			{#if description}
				<span class="text-ink-muted text-sm">{description}</span>
			{/if}
		</span>
		<IconChevronDown
			class={cn(
				'text-ink-muted size-4 shrink-0 transition-transform duration-150 ease-out motion-reduce:transition-none',
				open && 'rotate-180'
			)}
			aria-hidden="true"
		/>
	</CollapsiblePrimitive.Trigger>

	{#if open && children}
		<CollapsiblePrimitive.Content forceMount class="pt-loose">
			{@render children()}
		</CollapsiblePrimitive.Content>
	{/if}
</CollapsiblePrimitive.Root>
