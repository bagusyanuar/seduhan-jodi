<script module lang="ts">
	import type { ListUrlAdapter } from '@seduhan/web-core';
	import { userUseCases, type UserUseCases } from '../../application/user.use-cases';

	export interface UserListPageProps {
		useCases?: UserUseCases;
		listUrl?: ListUrlAdapter;
	}
</script>

<script lang="ts">
	import { resolve } from '$app/paths';
	import {
		Button,
		DataTableView,
		EmptyState,
		ForbiddenState,
		SearchField,
		Select,
		Typography,
		type SelectItem
	} from '@seduhan/ui';
	import { isErrorCode } from '@seduhan/web-core';
	import type { UserStatus } from '../../domain/user.entity';
	import { useUserPage } from '../hooks/use-user-page.svelte';

	let { useCases, listUrl }: UserListPageProps = $props();

	const page = useUserPage(
		() => useCases ?? userUseCases,
		() => listUrl
	);

	const isForbidden = $derived(isErrorCode(page.query.error, 'FORBIDDEN', 'OWNER_ONLY'));

	const statusItems: SelectItem[] = [
		{ value: '', label: 'Semua status' },
		{ value: 'active', label: 'Aktif' },
		{ value: 'inactive', label: 'Nonaktif' }
	];
</script>

<section aria-labelledby="users-heading" class="gap-loose flex flex-col">
	<Typography variant="heading" id="users-heading" class="sr-only">Daftar user</Typography>

	{#if isForbidden}
		<ForbiddenState homeHref={resolve('/(app)')} />
	{:else}
		<div class="gap-cozy flex flex-col sm:flex-row sm:items-center sm:justify-between">
			<SearchField
				bind:value={page.searchInput}
				onDebouncedChange={page.setDebouncedSearch}
				placeholder="Cari nama, username, atau email..."
				class="w-full sm:max-w-xs"
			/>
			<div class="w-full sm:w-44">
				<Select
					aria-label="Filter status"
					items={statusItems}
					value={page.statusFilter}
					onValueChange={(value) => {
						page.statusFilter =
							value === 'active' || value === 'inactive' ? (value as UserStatus) : '';
					}}
				/>
			</div>
		</div>

		<DataTableView
			table={page.table}
			isLoading={page.isInitialOrEmptyPlaceholder}
			isEmpty={page.isEmpty}
			isFetching={page.query.isFetching}
			errorMessage={page.query.isError
				? page.query.error instanceof Error
					? page.query.error.message
					: 'Terjadi kesalahan'
				: undefined}
			onRetry={() => void page.query.refetch()}
			labels={{ errorTitle: 'Gagal memuat daftar user', loading: 'Memuat daftar user' }}
		>
			{#snippet empty()}
				<EmptyState title={page.hasActiveFilters ? 'User tidak ditemukan' : 'Belum ada user'}>
					{#snippet description()}
						<p>
							{page.hasActiveFilters
								? 'Tidak ada user yang cocok dengan pencarian atau filter saat ini.'
								: 'Belum ada data user yang terdaftar.'}
						</p>
					{/snippet}
					{#snippet action()}
						{#if page.hasActiveFilters}
							<Button variant="secondary" onclick={page.resetFilters}>Reset filter</Button>
						{/if}
					{/snippet}
				</EmptyState>
			{/snippet}
		</DataTableView>
	{/if}
</section>
