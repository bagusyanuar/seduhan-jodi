<script lang="ts">
	import { QueryClient, QueryClientProvider } from '@tanstack/svelte-query';
	import type { Result, SessionProfile } from '@seduhan/web-core';
	import type { CompanyUseCases } from '$features/company/application/company.use-cases';
	import CompanySettingsPage from './CompanySettingsPage.svelte';

	interface CompanySettingsPageDemoProps {
		useCases: CompanyUseCases;
		onReloadProfile?: () => Promise<Result<SessionProfile>>;
	}

	let { useCases, onReloadProfile }: CompanySettingsPageDemoProps = $props();

	const queryClient = new QueryClient({
		defaultOptions: {
			queries: { retry: false },
			mutations: { retry: false }
		}
	});
</script>

<QueryClientProvider client={queryClient}>
	<CompanySettingsPage {useCases} {onReloadProfile} />
</QueryClientProvider>
