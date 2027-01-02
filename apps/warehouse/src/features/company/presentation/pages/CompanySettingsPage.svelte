<script lang="ts">
	import { resolve } from '$app/paths';
	import { createQuery } from '@tanstack/svelte-query';
	import { Button, Card, EmptyState, ForbiddenState, Skeleton, Typography } from '@seduhan/ui';
	import { ForbiddenError, isErrorCode, type Result, type SessionProfile } from '@seduhan/web-core';
	import { companyUseCases } from '$features/company/application/company.container';
	import type { CompanyUseCases } from '$features/company/application/company.use-cases';
	import type { Company, Warehouse } from '$features/company/domain/company.entity';
	import CompanyProfileCard from '$features/company/presentation/components/CompanyProfileCard.svelte';
	import SystemInfoCard from '$features/company/presentation/components/SystemInfoCard.svelte';
	import TaxStatusCard from '$features/company/presentation/components/TaxStatusCard.svelte';
	import WarehouseCard from '$features/company/presentation/components/WarehouseCard.svelte';
	import { companyKeys } from '$features/company/presentation/hooks/company.query-keys';

	interface CompanySettingsPageProps {
		useCases?: CompanyUseCases;
		onReloadProfile?: () => Promise<Result<SessionProfile>>;
	}

	let { useCases = companyUseCases, onReloadProfile }: CompanySettingsPageProps = $props();

	const companyQuery = createQuery(() => ({
		queryKey: companyKeys.detail(),
		queryFn: async () => {
			const result = await useCases.get();
			if (!result.success) throw result.error;
			return result.data;
		}
	}));

	const warehouseQuery = createQuery(() => ({
		queryKey: companyKeys.warehouse(),
		queryFn: async () => {
			const result = await useCases.getWarehouse();
			if (!result.success) throw result.error;
			return result.data;
		}
	}));

	function isForbidden(error: unknown): boolean {
		return error instanceof ForbiddenError || isErrorCode(error, 'FORBIDDEN');
	}

	const forbidden = $derived(
		(companyQuery.isError && isForbidden(companyQuery.error)) ||
			(warehouseQuery.isError && isForbidden(warehouseQuery.error))
	);

	async function refetchCompany(): Promise<Result<Company>> {
		const res = await companyQuery.refetch();
		if (res.isError) {
			return {
				success: false,
				error: res.error as never
			};
		}
		if (!res.data) {
			return useCases.get();
		}
		return { success: true, data: res.data };
	}

	async function refetchWarehouse(): Promise<Result<Warehouse | null>> {
		const res = await warehouseQuery.refetch();
		if (res.isError) {
			return {
				success: false,
				error: res.error as never
			};
		}
		return { success: true, data: res.data ?? null };
	}
</script>

{#if forbidden}
	<ForbiddenState homeHref={resolve('/(app)')} />
{:else}
	<div class="grid grid-cols-1 gap-6 lg:grid-cols-2">
		{#if companyQuery.isError}
			<Card>
				{#snippet header()}
					<Typography variant="heading" as="h2">Profil</Typography>
				{/snippet}
				<EmptyState title="Profil gagal dimuat">
					{#snippet description()}
						{companyQuery.error instanceof Error ? companyQuery.error.message : 'Terjadi kesalahan'}
					{/snippet}
					{#snippet action()}
						<Button variant="secondary" onclick={() => void companyQuery.refetch()}>
							Coba lagi
						</Button>
					{/snippet}
				</EmptyState>
			</Card>
		{:else if companyQuery.isPending}
			<Card>
				{#snippet header()}
					<Typography variant="heading" as="h2">Profil</Typography>
				{/snippet}
				<div class="gap-loose flex flex-col">
					<Skeleton class="h-9 w-full" />
					<Skeleton class="h-9 w-full" />
					<Skeleton class="h-20 w-full" />
					<Skeleton class="h-9 w-full" />
				</div>
			</Card>
		{:else if companyQuery.data}
			<CompanyProfileCard
				company={companyQuery.data}
				{useCases}
				{onReloadProfile}
				onRefetchCompany={refetchCompany}
			/>
		{/if}

		{#if warehouseQuery.isError}
			<Card>
				{#snippet header()}
					<Typography variant="heading" as="h2">Gudang</Typography>
				{/snippet}
				<EmptyState title="Data gudang gagal dimuat">
					{#snippet description()}
						{warehouseQuery.error instanceof Error
							? warehouseQuery.error.message
							: 'Terjadi kesalahan'}
					{/snippet}
					{#snippet action()}
						<Button variant="secondary" onclick={() => void warehouseQuery.refetch()}>
							Coba lagi
						</Button>
					{/snippet}
				</EmptyState>
			</Card>
		{:else if warehouseQuery.isPending}
			<Card>
				{#snippet header()}
					<Typography variant="heading" as="h2">Gudang</Typography>
				{/snippet}
				<div class="gap-loose flex flex-col">
					<Skeleton class="h-9 w-full" />
					<Skeleton class="h-20 w-full" />
					<Skeleton class="h-9 w-full" />
				</div>
			</Card>
		{:else if warehouseQuery.data}
			<WarehouseCard
				warehouse={warehouseQuery.data}
				{useCases}
				onRefetchWarehouse={refetchWarehouse}
			/>
		{:else}
			<Card>
				{#snippet header()}
					<Typography variant="heading" as="h2">Gudang</Typography>
				{/snippet}
				<EmptyState title="Gudang tidak ditemukan">
					{#snippet description()}
						Belum ada lokasi gudang terdaftar.
					{/snippet}
				</EmptyState>
			</Card>
		{/if}

		{#if companyQuery.isError}
			<Card>
				{#snippet header()}
					<Typography variant="heading" as="h2">Pajak</Typography>
				{/snippet}
				<EmptyState title="Status pajak gagal dimuat">
					{#snippet description()}
						{companyQuery.error instanceof Error ? companyQuery.error.message : 'Terjadi kesalahan'}
					{/snippet}
					{#snippet action()}
						<Button variant="secondary" onclick={() => void companyQuery.refetch()}>
							Coba lagi
						</Button>
					{/snippet}
				</EmptyState>
			</Card>
		{:else if companyQuery.isPending}
			<Card>
				{#snippet header()}
					<Typography variant="heading" as="h2">Pajak</Typography>
				{/snippet}
				<div class="gap-loose flex flex-col">
					<Skeleton class="h-12 w-full" />
					<Skeleton class="h-6 w-48" />
				</div>
			</Card>
		{:else if companyQuery.data}
			<TaxStatusCard tax={companyQuery.data.tax} />
		{/if}

		{#if companyQuery.isError}
			<Card>
				{#snippet header()}
					<Typography variant="heading" as="h2">Info sistem</Typography>
				{/snippet}
				<EmptyState title="Info sistem gagal dimuat">
					{#snippet description()}
						{companyQuery.error instanceof Error ? companyQuery.error.message : 'Terjadi kesalahan'}
					{/snippet}
					{#snippet action()}
						<Button variant="secondary" onclick={() => void companyQuery.refetch()}>
							Coba lagi
						</Button>
					{/snippet}
				</EmptyState>
			</Card>
		{:else if companyQuery.isPending}
			<Card>
				{#snippet header()}
					<Typography variant="heading" as="h2">Info sistem</Typography>
				{/snippet}
				<div class="gap-loose flex flex-col">
					<Skeleton class="h-12 w-full" />
				</div>
			</Card>
		{:else if companyQuery.data}
			<SystemInfoCard company={companyQuery.data} />
		{/if}
	</div>
{/if}
