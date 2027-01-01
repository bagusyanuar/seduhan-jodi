<script module lang="ts">
	import type { ThemeToggleLabels } from './theme-toggle.options';

	export type ThemeToggleProps = {
		labels?: Partial<ThemeToggleLabels>;
		class?: string;
	};
</script>

<script lang="ts">
	import { DropdownMenu as DropdownMenuPrimitive } from 'bits-ui';
	import IconCheck from '~icons/lucide/check';
	import IconMonitor from '~icons/lucide/monitor';
	import IconMoon from '~icons/lucide/moon';
	import IconSun from '~icons/lucide/sun';
	import {
		getThemePreference,
		setThemePreference,
		type ThemePreference
	} from '../../theme/theme.svelte';
	import { FLOATING_SURFACE } from '../../utils/floating';
	import { Button } from '../button';
	import { dropdownMenuItemVariants } from '../dropdown-menu/dropdown-menu.variants';
	import { DEFAULT_THEME_LABELS, THEME_OPTIONS } from './theme-toggle.options';

	let { labels, class: className }: ThemeToggleProps = $props();

	const text = $derived({ ...DEFAULT_THEME_LABELS, ...labels });
	const preference = $derived(getThemePreference());
</script>

<DropdownMenuPrimitive.Root>
	<DropdownMenuPrimitive.Trigger>
		{#snippet child({ props })}
			<Button {...props} variant="ghost" size="icon" class={className} aria-label={text.trigger}>
				{#if preference === 'light'}
					<IconSun class="size-4" aria-hidden="true" />
				{:else if preference === 'dark'}
					<IconMoon class="size-4" aria-hidden="true" />
				{:else}
					<IconMonitor class="size-4" aria-hidden="true" />
				{/if}
			</Button>
		{/snippet}
	</DropdownMenuPrimitive.Trigger>
	<DropdownMenuPrimitive.Portal>
		<DropdownMenuPrimitive.Content
			align="end"
			sideOffset={4}
			class={`${FLOATING_SURFACE} z-50 min-w-44 p-1 outline-none`}
		>
			<DropdownMenuPrimitive.RadioGroup
				value={preference}
				onValueChange={(value) => setThemePreference(value as ThemePreference)}
			>
				{#each THEME_OPTIONS as option (option.value)}
					<DropdownMenuPrimitive.RadioItem
						value={option.value}
						textValue={text[option.key]}
						class={dropdownMenuItemVariants()}
					>
						{#snippet children({ checked })}
							<span class="flex size-4 shrink-0 items-center" aria-hidden="true">
								{#if checked}
									<IconCheck class="size-4" />
								{/if}
							</span>
							<span class="min-w-0 flex-1 truncate">{text[option.key]}</span>
						{/snippet}
					</DropdownMenuPrimitive.RadioItem>
				{/each}
			</DropdownMenuPrimitive.RadioGroup>
		</DropdownMenuPrimitive.Content>
	</DropdownMenuPrimitive.Portal>
</DropdownMenuPrimitive.Root>
