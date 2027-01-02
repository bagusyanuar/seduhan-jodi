<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import { fn } from 'storybook/test';
	import HeaderDemo from './Header.demo.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/Header',
		component: HeaderDemo,
		args: { onLogout: fn(), withBreadcrumbs: false },
		argTypes: { withBreadcrumbs: { control: 'boolean' } }
	});
</script>

<Story name="Playground" />
<Story name="Dengan breadcrumb" args={{ withBreadcrumbs: true }} />
<Story name="Dengan menu akun lengkap" args={{ onOpenProfile: fn(), onChangePassword: fn() }} />
<Story name="Gelap" globals={{ theme: 'Gelap' }} />
