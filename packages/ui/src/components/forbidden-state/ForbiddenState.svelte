<script module lang="ts">
	export interface ForbiddenStateProps {
		homeHref: string;
	}
</script>

<script lang="ts">
	import Button from '../button/Button.svelte';
	import EmptyState from '../empty-state/EmptyState.svelte';

	let { homeHref }: ForbiddenStateProps = $props();
</script>

<EmptyState title="Kamu tidak punya akses ke halaman ini">
	{#snippet description()}
		<p>Minta akses ke admin bila kamu membutuhkannya.</p>
	{/snippet}
	{#snippet action()}
		<Button variant="secondary" href={homeHref}>Ke Dashboard</Button>
	{/snippet}
</EmptyState>
