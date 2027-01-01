<script lang="ts">
	import '../app.css';
	import { Toaster } from '@seduhan/ui';
	import { QueryClientProvider } from '@tanstack/svelte-query';
	import type { Snippet } from 'svelte';
	import { queryClient } from '$lib/shared/infrastructure/query-client';

	let { children }: { children: Snippet } = $props();
</script>

<QueryClientProvider client={queryClient}>
	{@render children()}
	<Toaster />
</QueryClientProvider>
