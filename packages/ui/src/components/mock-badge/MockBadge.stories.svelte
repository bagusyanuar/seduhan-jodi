<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import MockBadge from './MockBadge.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/MockBadge',
		component: MockBadge,
		args: { active: true },
		argTypes: { active: { control: 'boolean' } }
	});
</script>

<Story name="Playground" />
<Story name="Tidak aktif" args={{ active: false }} />
<Story name="Gelap" globals={{ theme: 'Gelap' }} />
