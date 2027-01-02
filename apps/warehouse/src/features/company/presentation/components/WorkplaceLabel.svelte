<script lang="ts">
	import { untrack } from 'svelte';
	import { locationLookupUseCases } from '$features/company/application/location-lookup.container';
	import type { LocationLookupUseCases } from '$features/company/application/location-lookup.use-cases';
	import { useLocationLookup } from '$features/company/presentation/hooks/use-location-lookup.svelte';
	import { session } from '$lib/shared/infrastructure/api';

	interface WorkplaceLabelProps {
		companyName?: string;
		useCases?: LocationLookupUseCases;
	}

	let { companyName, useCases = locationLookupUseCases }: WorkplaceLabelProps = $props();

	const resolvedCompanyName = $derived(companyName ?? session.profile?.company.name ?? '');
	const warehouseQuery = useLocationLookup(untrack(() => useCases));
	const warehouseName = $derived(warehouseQuery.data?.[0]?.name ?? null);
</script>

{#if resolvedCompanyName}
	<span class="text-ink-muted hidden text-sm lg:inline">
		{warehouseName ? `${resolvedCompanyName} · ${warehouseName}` : resolvedCompanyName}
	</span>
{/if}
