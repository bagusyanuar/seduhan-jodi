<script module lang="ts">
	export type { DropdownMenuItem, DropdownMenuProps } from './dropdown-menu.types';
</script>

<script lang="ts">
	import { DropdownMenu as DropdownMenuPrimitive } from 'bits-ui';
	import { cn } from '../../utils/cn';
	import { FLOATING_SURFACE } from '../../utils/floating';
	import type { DropdownMenuProps } from './dropdown-menu.types';
	import { dropdownMenuItemVariants } from './dropdown-menu.variants';

	let {
		trigger,
		items,
		header,
		open = $bindable(false),
		align = 'end',
		class: className,
		...rest
	}: DropdownMenuProps = $props();
</script>

<DropdownMenuPrimitive.Root bind:open>
	<DropdownMenuPrimitive.Trigger>
		{#snippet child({ props })}
			{@render trigger({ props })}
		{/snippet}
	</DropdownMenuPrimitive.Trigger>
	<DropdownMenuPrimitive.Portal>
		<DropdownMenuPrimitive.Content
			{...rest}
			{align}
			sideOffset={4}
			class={cn(FLOATING_SURFACE, 'z-50 min-w-44 p-1 outline-none', className)}
		>
			{#if header}
				<div role="presentation" class="border-line mb-1 border-b px-2 py-1.5">
					{@render header()}
				</div>
			{/if}
			{#each items as item, index (index)}
				<DropdownMenuPrimitive.Item
					textValue={item.label}
					disabled={item.disabled}
					onSelect={item.onSelect}
					class={dropdownMenuItemVariants({ tone: item.tone })}
				>
					{#if item.icon}
						<span class="flex size-4 shrink-0 items-center" aria-hidden="true">
							{@render item.icon()}
						</span>
					{/if}
					<span class="min-w-0 flex-1 truncate">{item.label}</span>
				</DropdownMenuPrimitive.Item>
			{/each}
		</DropdownMenuPrimitive.Content>
	</DropdownMenuPrimitive.Portal>
</DropdownMenuPrimitive.Root>
