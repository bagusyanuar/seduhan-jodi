<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import Badge, { type BadgeProps } from './Badge.svelte';

	const tones = ['neutral', 'success', 'warning', 'danger', 'info'] as const;

	const { Story } = defineMeta({
		title: 'Komponen/Badge',
		component: Badge,
		render: template,
		args: { tone: 'neutral' },
		argTypes: { tone: { control: 'select', options: tones } }
	});
</script>

{#snippet template(args: BadgeProps)}
	<Badge {...args}>Aktif</Badge>
{/snippet}

{#snippet allTones()}
	<div class="gap-cozy flex flex-wrap">
		{#each tones as tone (tone)}
			<Badge {tone}>{tone}</Badge>
		{/each}
	</div>
{/snippet}

<Story name="Playground" />
<Story name="Semua tone">
	{#snippet template()}{@render allTones()}{/snippet}
</Story>
<Story name="Gelap" globals={{ theme: 'Gelap' }}>
	{#snippet template()}{@render allTones()}{/snippet}
</Story>
