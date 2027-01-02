<script lang="ts">
	import type { ListUrlAdapter } from '@seduhan/web-core';
	import { QueryClient, QueryClientProvider } from '@tanstack/svelte-query';
	import type { UserUseCases } from '../../application/user.use-cases';
	import UserListPage from './UserListPage.svelte';

	let { useCases, listUrl }: { useCases: UserUseCases; listUrl?: ListUrlAdapter } = $props();

	const queryClient = new QueryClient({
		defaultOptions: {
			queries: {
				retry: false
			}
		}
	});
</script>

<QueryClientProvider client={queryClient}>
	<UserListPage {useCases} {listUrl} />
</QueryClientProvider>
