<script lang="ts">
	import { resolve } from '$app/paths';
	import { Button, EmptyState } from '@seduhan/ui';
</script>

<EmptyState title="Kamu tidak punya akses ke halaman ini">
	{#snippet description()}
		<p>Minta akses ke admin bila kamu membutuhkannya.</p>
	{/snippet}
	{#snippet action()}
		<Button variant="secondary" href={resolve('/(app)')}>Ke Dashboard</Button>
	{/snippet}
</EmptyState>
