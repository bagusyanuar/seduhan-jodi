<script module lang="ts">
	export interface RouteErrorProps {
		status: number;
		homeHref: string;
		onReload?: () => void;
	}
</script>

<script lang="ts">
	import Button from '../button/Button.svelte';
	import EmptyState from '../empty-state/EmptyState.svelte';
	import Typography from '../typography/Typography.svelte';

	let { status, homeHref, onReload = () => location.reload() }: RouteErrorProps = $props();

	const isNotFound = $derived(status === 404);
</script>

<main class="flex min-h-dvh items-center justify-center p-6">
	<div class="gap-loose flex w-full max-w-md flex-col items-center text-center">
		<Typography variant="heading" as="h1">
			{isNotFound ? 'Halaman tidak ditemukan' : 'Terjadi kesalahan'}
		</Typography>
		<EmptyState class="w-full">
			{#snippet description()}
				<p>
					{isNotFound
						? 'Alamat yang kamu buka tidak ada atau sudah dipindahkan.'
						: 'Halaman tidak bisa ditampilkan. Coba muat ulang.'}
				</p>
			{/snippet}
			{#snippet action()}
				{#if isNotFound}
					<Button variant="primary" href={homeHref}>Ke Dashboard</Button>
				{:else}
					<Button variant="primary" onclick={onReload}>Muat ulang</Button>
					<Button variant="secondary" href={homeHref}>Ke Dashboard</Button>
				{/if}
			{/snippet}
		</EmptyState>
	</div>
</main>
