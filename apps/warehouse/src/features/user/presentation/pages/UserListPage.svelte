<script module lang="ts">
	import { userUseCases, type UserUseCases } from '../../application/user.use-cases';

	export interface UserListPageProps {
		useCases?: UserUseCases;
	}
</script>

<script lang="ts">
	import {
		Button,
		DataTable,
		DataTablePageSize,
		DataTablePagination,
		EmptyState,
		SearchField,
		Select,
		Skeleton,
		Typography,
		type SelectItem
	} from '@seduhan/ui';
	import type { UserStatus } from '../../domain/user.entity';
	import { useUserPage } from '../hooks/use-user-page.svelte';

	let { useCases }: UserListPageProps = $props();

	const page = useUserPage(() => useCases ?? userUseCases);

	const statusItems: SelectItem[] = [
		{ value: '', label: 'Semua status' },
		{ value: 'active', label: 'Aktif' },
		{ value: 'inactive', label: 'Nonaktif' }
	];
</script>

<section aria-labelledby="users-heading" class="gap-loose flex flex-col">
	<Typography variant="heading" id="users-heading" class="sr-only">Daftar user</Typography>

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

	{#if page.query.isError}
		<EmptyState title="Gagal memuat daftar user">
			{#snippet description()}
				<p>{page.query.error instanceof Error ? page.query.error.message : 'Terjadi kesalahan'}</p>
			{/snippet}
			{#snippet action()}
				<Button variant="primary" onclick={() => void page.query.refetch()}>Coba lagi</Button>
			{/snippet}
		</EmptyState>
	{:else if page.isInitialOrEmptyPlaceholder}
		<div class="gap-tight flex flex-col" aria-busy="true" aria-label="Memuat daftar user">
			{#each Array.from({ length: 6 }, (_, idx) => idx) as idx (idx)}
				<Skeleton class="h-10 w-full" />
			{/each}
		</div>
	{:else if page.isEmpty}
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
	{:else}
		<DataTable table={page.table} isFetching={page.query.isFetching} />
		<footer class="gap-cozy flex flex-col items-center justify-between sm:flex-row">
			<DataTablePageSize table={page.table} />
			<DataTablePagination table={page.table} />
		</footer>
	{/if}
</section>
