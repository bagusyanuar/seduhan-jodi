<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import Typography, { type TypographyProps } from './Typography.svelte';

	const variants = ['title', 'heading', 'subheading', 'body', 'muted', 'label'] as const;

	const { Story } = defineMeta({
		title: 'Komponen/Typography',
		component: Typography,
		render: template,
		args: { variant: 'body' },
		argTypes: {
			variant: { control: 'select', options: variants },
			as: { control: 'select', options: ['h1', 'h2', 'h3', 'p', 'span'] }
		}
	});
</script>

{#snippet template(args: TypographyProps)}
	<Typography {...args}>Penerimaan barang dari pemasok</Typography>
{/snippet}

{#snippet scale()}
	<div class="gap-cozy flex flex-col">
		{#each variants as variant (variant)}
			<Typography {variant} as={variant === 'title' ? 'h1' : 'p'}>
				{variant}: Daftar barang
			</Typography>
		{/each}
	</div>
{/snippet}

<Story name="Playground" />
<Story name="Skala">
	{#snippet template()}{@render scale()}{/snippet}
</Story>
<Story name="Gelap" globals={{ theme: 'Gelap' }}>
	{#snippet template()}{@render scale()}{/snippet}
</Story>
