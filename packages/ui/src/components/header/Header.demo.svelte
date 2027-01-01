<script lang="ts">
	import Header from './Header.svelte';
	import MockBadge from '../mock-badge/MockBadge.svelte';

	/** Harness for the test and the stories. */
	let {
		onLogout = () => {},
		onChangePassword,
		withBreadcrumbs = false
	}: {
		onLogout?: () => void;
		onChangePassword?: () => void;
		withBreadcrumbs?: boolean;
	} = $props();
</script>

<Header
	title="User"
	breadcrumbs={withBreadcrumbs
		? [{ label: 'Pengaturan', href: '/settings' }, { label: 'User' }]
		: undefined}
	user={{ name: 'Yuli Mock', companyName: 'PT Yuli Distribusi' }}
	{onLogout}
	{onChangePassword}
>
	{#snippet actions()}<MockBadge active />{/snippet}
</Header>
