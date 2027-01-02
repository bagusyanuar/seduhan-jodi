<script lang="ts">
	import { createQuery } from '@tanstack/svelte-query';
	import { locationLookupUseCases } from '$features/company/application/location-lookup.container';
	import type { LocationLookupUseCases } from '$features/company/application/location-lookup.use-cases';
	import { locationLookupKeys } from '$features/company/presentation/hooks/company.query-keys';
	import { session } from '$lib/shared/infrastructure/api';

	interface WorkplaceLabelProps {
		companyName?: string;
		useCases?: LocationLookupUseCases;
	}

	let { companyName, useCases = locationLookupUseCases }: WorkplaceLabelProps = $props();

	const resolvedCompanyName = $derived(companyName ?? session.profile?.company.name ?? '');

	const warehouseQuery = createQuery(() => ({
		queryKey: locationLookupKeys.all,
		queryFn: async () => {
			const result = await useCases.listWarehouses();
			if (!result.success) throw result.error;
			return result.data;
		}
	}));

	const warehouseName = $derived(warehouseQuery.data?.[0]?.name ?? null);
</script>

{#if resolvedCompanyName}
	<span class="text-ink-muted hidden text-sm lg:inline">
		{warehouseName ? `${resolvedCompanyName} · ${warehouseName}` : resolvedCompanyName}
	</span>
{/if}
