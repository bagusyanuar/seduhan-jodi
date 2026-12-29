<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import Skeleton from './Skeleton.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/Skeleton',
		component: Skeleton,
		args: { class: 'h-9 w-72' },
		argTypes: { class: { control: 'text' } }
	});
</script>

{#snippet rows()}
	<div class="gap-cozy flex w-96 flex-col">
		<Skeleton class="h-6 w-40" />
		<Skeleton class="h-9 w-full" />
		<Skeleton class="h-9 w-full" />
	</div>
{/snippet}

<Story name="Playground" />
<Story name="Baris tabel">
	{#snippet template()}{@render rows()}{/snippet}
</Story>
<Story name="Gelap" globals={{ theme: 'Gelap' }}>
	{#snippet template()}{@render rows()}{/snippet}
</Story>
