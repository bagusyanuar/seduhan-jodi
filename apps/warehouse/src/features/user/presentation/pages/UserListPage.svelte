<script module lang="ts">
	import type { ListUrlAdapter } from '@seduhan/web-core';
	import type { RoleLookupUseCases } from '$features/role/application/role-lookup.use-cases';
	import { userUseCases, type UserUseCases } from '../../application/user.use-cases';

	export interface UserListPageProps {
		useCases?: UserUseCases;
		roleUseCases?: RoleLookupUseCases;
		listUrl?: ListUrlAdapter;
		canManage?: boolean;
	}
</script>

<script lang="ts">
	import { tick } from 'svelte';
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
	import { can, isErrorCode } from '@seduhan/web-core';
	import { roleLookupUseCases } from '$features/role/application/role-lookup.use-cases';
	import { useRoleLookup } from '$features/role/presentation/hooks/use-role-lookup.svelte';
	import { session } from '$lib/shared/infrastructure/api';
	import type { CreatedUser, UserStatus } from '../../domain/user.entity';
	import TemporaryPasswordDialog from '../components/TemporaryPasswordDialog.svelte';
	import UserFormDialog from '../components/UserFormDialog.svelte';
	import { useUserPage } from '../hooks/use-user-page.svelte';

	let { useCases, roleUseCases, listUrl, canManage: canManageProp }: UserListPageProps = $props();

	const canManage = $derived(canManageProp ?? can(session.profile, 'org.user.manage'));

	const page = useUserPage(
		() => useCases ?? userUseCases,
		() => listUrl
	);

	const roleLookup = useRoleLookup(() => roleUseCases ?? roleLookupUseCases);

	const isForbidden = $derived(isErrorCode(page.query.error, 'FORBIDDEN', 'OWNER_ONLY'));

	const statusItems: SelectItem[] = [
		{ value: '', label: 'Semua status' },
		{ value: 'active', label: 'Aktif' },
		{ value: 'inactive', label: 'Nonaktif' }
	];

	const roleItems = $derived.by<SelectItem[]>(() => {
		const roles = roleLookup.data ?? [];
		const items: SelectItem[] = [
			{ value: '', label: 'Semua role' },
			...roles.map((role) => ({ value: role.id, label: role.name }))
		];
		if (page.roleFilter !== '' && !roles.some((role) => role.id === page.roleFilter)) {
			if (roleLookup.isSuccess) {
				items.push({ value: page.roleFilter, label: 'Role tidak tersedia' });
			} else if (roleLookup.isError) {
				items.push({ value: page.roleFilter, label: 'Gagal memuat role' });
			}
		}
		return items;
	});

	let formOpen = $state(false);
	let createdUser = $state<CreatedUser | null>(null);
	let passwordOpen = $state(false);

	async function handleCreated(created: CreatedUser): Promise<void> {
		await tick();
		createdUser = created;
		passwordOpen = true;
	}

	function handlePasswordClose(): void {
		passwordOpen = false;
		createdUser = null;
	}
</script>

<section aria-labelledby="users-heading" class="gap-loose flex flex-col">
	<Typography variant="heading" id="users-heading" class="sr-only">Daftar user</Typography>

	{#if isForbidden}
		<ForbiddenState homeHref={resolve('/(app)')} />
	{:else}
		<div class="gap-cozy flex flex-col sm:flex-row sm:items-center sm:justify-between">
			<div class="gap-cozy flex flex-1 flex-col sm:flex-row sm:items-center">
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
				<div class="w-full sm:w-48">
					<Select
						aria-label="Filter role"
						items={roleItems}
						value={page.roleFilter}
						onValueChange={(value: string) => {
							page.roleFilter = value;
						}}
					/>
				</div>
			</div>
			{#if canManage}
				<Button variant="primary" onclick={() => (formOpen = true)}>Tambah user</Button>
			{/if}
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

		{#if canManage}
			<UserFormDialog bind:open={formOpen} {useCases} {roleUseCases} onCreated={handleCreated} />

			{#if createdUser}
				<TemporaryPasswordDialog
					bind:open={passwordOpen}
					userName={createdUser.user.name}
					username={createdUser.user.username}
					temporaryPassword={createdUser.temporaryPassword}
					onClose={handlePasswordClose}
				/>
			{/if}
		{/if}
	{/if}
</section>
