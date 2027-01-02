<script lang="ts">
	import type { Result, SessionProfile } from '@seduhan/web-core';
	import { QueryClient, QueryClientProvider } from '@tanstack/svelte-query';
	import type { CredentialUseCases } from '../../application/credential.use-cases';
	import LoginPage from './LoginPage.svelte';

	let {
		useCases,
		onSignIn,
		onSuccess
	}: {
		useCases: CredentialUseCases;
		onSignIn?: (accessToken: string) => Promise<Result<SessionProfile>>;
		onSuccess?: () => Promise<void> | void;
	} = $props();

	const queryClient = new QueryClient({
		defaultOptions: {
			mutations: { retry: false }
		}
	});
</script>

<QueryClientProvider client={queryClient}>
	<LoginPage {useCases} {onSignIn} {onSuccess} />
</QueryClientProvider>
