<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import DescriptionListDemo from './DescriptionList.demo.svelte';
	import type { DescriptionListProps } from './description-list.types';

	const { Story } = defineMeta({
		title: 'Komponen/DescriptionList',
		component: DescriptionListDemo,
		render: template,
		args: {
			columns: 2,
			labels: { empty: '-' }
		},
		argTypes: {
			columns: { control: 'select', options: [1, 2, 3] },
			labels: { control: 'object' }
		}
	});
</script>

{#snippet template(args: Partial<DescriptionListProps>)}
	<DescriptionListDemo {...args} />
{/snippet}

<Story name="Playground" />
<Story name="SatuKolom" args={{ columns: 1 }} />
<Story name="TigaKolom" args={{ columns: 3 }} />
<Story name="Gelap" globals={{ theme: 'Gelap' }} />
