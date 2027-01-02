<script lang="ts">
	import { Toaster } from '@seduhan/ui';
	import type { ListUrlAdapter } from '@seduhan/web-core';
	import { QueryClient, QueryClientProvider } from '@tanstack/svelte-query';
	import type { RoleLookupUseCases } from '$features/role/application/role-lookup.use-cases';
	import type { UserUseCases } from '../../application/user.use-cases';
	import UserListPage from './UserListPage.svelte';

	let {
		useCases,
		roleUseCases,
		listUrl,
		canManage,
		queryClient
	}: {
		useCases: UserUseCases;
		roleUseCases?: RoleLookupUseCases;
		listUrl?: ListUrlAdapter;
		canManage?: boolean;
		queryClient?: QueryClient;
	} = $props();

	const defaultQueryClient = new QueryClient({
		defaultOptions: {
			queries: {
				retry: false
			}
		}
	});
</script>

<QueryClientProvider client={queryClient ?? defaultQueryClient}>
	<UserListPage {useCases} {roleUseCases} {listUrl} {canManage} />
	<Toaster />
</QueryClientProvider>
