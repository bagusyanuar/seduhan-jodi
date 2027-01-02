<script lang="ts">
	import type { Result, SessionProfile } from '@seduhan/web-core';
	import { QueryClient, QueryClientProvider } from '@tanstack/svelte-query';
	import type { CredentialUseCases } from '../../application/credential.use-cases';
	import ChangePasswordPage from './ChangePasswordPage.svelte';

	let {
		useCases,
		isForced,
		onReloadProfile,
		onSuccess
	}: {
		useCases: CredentialUseCases;
		isForced?: () => boolean;
		onReloadProfile?: () => Promise<Result<SessionProfile>>;
		onSuccess?: (wasForced: boolean) => Promise<void> | void;
	} = $props();

	const queryClient = new QueryClient({
		defaultOptions: {
			mutations: { retry: false }
		}
	});
</script>

<QueryClientProvider client={queryClient}>
	<ChangePasswordPage {useCases} {isForced} {onReloadProfile} {onSuccess} />
</QueryClientProvider>
