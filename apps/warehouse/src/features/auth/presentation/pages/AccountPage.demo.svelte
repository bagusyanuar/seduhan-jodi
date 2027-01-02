<script lang="ts">
	import { Toaster } from '@seduhan/ui';
	import type { Result, SessionProfile } from '@seduhan/web-core';
	import { QueryClient, QueryClientProvider } from '@tanstack/svelte-query';
	import type { AccountUseCases } from '../../application/account.use-cases';
	import AccountPage from './AccountPage.svelte';

	let {
		useCases,
		profile,
		onReloadProfile,
		onEndSession,
		onClearQuery,
		onNavigateLogin
	}: {
		useCases: AccountUseCases;
		profile: SessionProfile;
		onReloadProfile?: () => Promise<Result<SessionProfile>>;
		onEndSession?: () => void;
		onClearQuery?: () => void;
		onNavigateLogin?: () => Promise<void> | void;
	} = $props();

	const queryClient = new QueryClient({
		defaultOptions: {
			queries: { retry: false },
			mutations: { retry: false }
		}
	});
</script>

<QueryClientProvider client={queryClient}>
	<Toaster />
	<AccountPage
		{useCases}
		{profile}
		{onReloadProfile}
		{onEndSession}
		{onClearQuery}
		{onNavigateLogin}
	/>
</QueryClientProvider>
