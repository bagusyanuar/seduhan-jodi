<script lang="ts">
	import { QueryClient, QueryClientProvider } from '@tanstack/svelte-query';
	import type { Result, SessionProfile } from '@seduhan/web-core';
	import type { CompanyUseCases } from '$features/company/application/company.use-cases';
	import type { LocationLookupUseCases } from '$features/company/application/location-lookup.use-cases';
	import type { Company, Warehouse } from '$features/company/domain/company.entity';
	import CompanyProfileCard from './CompanyProfileCard.svelte';
	import WarehouseCard from './WarehouseCard.svelte';
	import WorkplaceLabel from './WorkplaceLabel.svelte';

	interface Props {
		queryClient?: QueryClient;
		company?: Company;
		warehouse?: Warehouse;
		companyUseCases?: CompanyUseCases;
		locationLookupUseCases?: LocationLookupUseCases;
		companyName?: string;
		onReloadProfile?: () => Promise<Result<SessionProfile>>;
		onRefetchCompany?: () => Promise<Result<Company>>;
		onRefetchWarehouse?: () => Promise<Result<Warehouse | null>>;
	}

	let {
		queryClient = new QueryClient({
			defaultOptions: {
				queries: { retry: false },
				mutations: { retry: false }
			}
		}),
		company,
		warehouse,
		companyUseCases,
		locationLookupUseCases,
		companyName,
		onReloadProfile,
		onRefetchCompany,
		onRefetchWarehouse
	}: Props = $props();
</script>

<QueryClientProvider client={queryClient}>
	{#if company && companyUseCases}
		<CompanyProfileCard
			{company}
			useCases={companyUseCases}
			{onReloadProfile}
			onRefetchCompany={onRefetchCompany ?? (() => companyUseCases.get())}
		/>
	{:else if warehouse && companyUseCases}
		<WarehouseCard
			{warehouse}
			useCases={companyUseCases}
			onRefetchWarehouse={onRefetchWarehouse ?? (() => companyUseCases.getWarehouse())}
		/>
	{:else if locationLookupUseCases}
		<WorkplaceLabel {companyName} useCases={locationLookupUseCases} />
	{/if}
</QueryClientProvider>
