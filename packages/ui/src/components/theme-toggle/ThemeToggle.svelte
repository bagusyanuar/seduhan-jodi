<script module lang="ts">
	import type { ThemeToggleLabels } from './theme-toggle.options';

	export type ThemeToggleProps = {
		labels?: Partial<ThemeToggleLabels>;
		class?: string;
	};
</script>

<script lang="ts">
	import IconCheck from '~icons/lucide/check';
	import IconMonitor from '~icons/lucide/monitor';
	import IconMoon from '~icons/lucide/moon';
	import IconSun from '~icons/lucide/sun';
	import { getThemePreference, setThemePreference } from '../../theme/theme.svelte';
	import { Button } from '../button';
	import { DropdownMenu, type DropdownMenuItem } from '../dropdown-menu';
	import { DEFAULT_THEME_LABELS, THEME_OPTIONS } from './theme-toggle.options';

	let { labels, class: className }: ThemeToggleProps = $props();

	const text = $derived({ ...DEFAULT_THEME_LABELS, ...labels });
	const preference = $derived(getThemePreference());
	const items: DropdownMenuItem[] = $derived(
		THEME_OPTIONS.map((option) => ({
			label: text[option.key],
			icon: option.value === preference ? selected : undefined,
			onSelect: () => setThemePreference(option.value)
		}))
	);
</script>

{#snippet selected()}<IconCheck class="size-4" />{/snippet}

<DropdownMenu {items}>
	{#snippet trigger({ props })}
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
</DropdownMenu>
