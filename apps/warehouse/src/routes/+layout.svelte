<script lang="ts">
	import '../app.css';
	import { Toaster } from '@seduhan/ui';
	import { QueryClientProvider } from '@tanstack/svelte-query';
	import { onMount, type Snippet } from 'svelte';
	import { queryClient } from '$lib/shared/infrastructure/query-client';
	import { removeSplash } from '$lib/shared/splash';

	let { children }: { children: Snippet } = $props();

	onMount(() => {
		removeSplash();
	});
</script>

<QueryClientProvider client={queryClient}>
	{@render children()}
	<Toaster position="top-center" />
</QueryClientProvider>
