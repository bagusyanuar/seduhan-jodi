<script lang="ts">
	import { untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import {
		Badge,
		Button,
		Card,
		ConfirmDialog,
		EmptyState,
		Skeleton,
		Table,
		TableBody,
		TableCell,
		TableHead,
		TableHeader,
		TableRow,
		Typography,
		toast
	} from '@seduhan/ui';
	import { AppError, formatDateTime, isErrorCode, mapApiError } from '@seduhan/web-core';
	import { useQueryClient } from '@tanstack/svelte-query';
	import type { AccountUseCases } from '$features/auth/application/account.use-cases';
	import type { AccountSession } from '$features/auth/domain/account-session.entity';
	import { describeUserAgent } from '$features/auth/domain/user-agent';
	import { useAccountMutations } from '$features/auth/presentation/hooks/use-account-mutations.svelte';
	import { useSessionsQuery } from '$features/auth/presentation/hooks/use-account-sessions.svelte';
	import { session } from '$lib/shared/infrastructure/api';

	interface SessionsCardProps {
		useCases?: AccountUseCases;
		onEndSession?: () => void;
		onClearQuery?: () => void;
		onNavigateLogin?: () => Promise<void> | void;
	}

	let { useCases, onEndSession, onClearQuery, onNavigateLogin }: SessionsCardProps = $props();

	const queryClient = useQueryClient();
	const sessionsQuery = untrack(() => useSessionsQuery(useCases));
	const mutations = untrack(() => useAccountMutations(useCases));

	let revokeTarget = $state<AccountSession | null>(null);
	let revokeOpen = $state(false);
	let logoutAllOpen = $state(false);

	const sortedSessions = $derived.by(() => {
		const list = sessionsQuery.data ?? [];
		return [...list].sort((a, b) => {
			if (a.isCurrent !== b.isCurrent) return a.isCurrent ? -1 : 1;
			return b.lastUsedAt.getTime() - a.lastUsedAt.getTime();
		});
	});

	function openRevoke(target: AccountSession): void {
		revokeTarget = target;
		revokeOpen = true;
	}

	function sessionLabel(item: AccountSession): string {
		const device = describeUserAgent(item.userAgent);
		return item.ip ? `${device} (${item.ip})` : device;
	}

	async function handleConfirmRevoke(): Promise<void> {
		if (!revokeTarget) return;
		try {
			await mutations.revokeSession.mutateAsync(revokeTarget.id);
			toast.success('Sesi diputus');
		} catch (error) {
			const appError = error instanceof AppError ? error : mapApiError(error);
			toast.error(appError.message);
			if (isErrorCode(appError, 'NOT_FOUND')) {
				return;
			}
			throw appError;
		}
	}

	async function handleConfirmLogoutAll(): Promise<void> {
		try {
			await mutations.logoutAll.mutateAsync();
		} catch (error) {
			const appError = error instanceof AppError ? error : mapApiError(error);
			toast.error(appError.message);
			throw appError;
		}

		if (onEndSession) {
			onEndSession();
		} else {
			session.end();
		}

		if (onClearQuery) {
			onClearQuery();
		} else {
			queryClient.clear();
		}

		if (onNavigateLogin) {
			await onNavigateLogin();
		} else {
			await goto(resolve('/login'), { replaceState: true });
		}
	}
</script>

<Card>
	{#snippet header()}
		<Typography variant="heading" as="h2">Sesi aktif</Typography>
	{/snippet}

	{#if sessionsQuery.isPending}
		<div
			role="status"
			aria-busy="true"
			aria-label="Memuat sesi aktif"
			class="gap-cozy flex flex-col"
		>
			<Skeleton class="h-10 w-full" />
			<Skeleton class="h-10 w-full" />
		</div>
	{:else if sessionsQuery.isError}
		<EmptyState title="Gagal memuat sesi aktif">
			{#snippet description()}
				<p>{sessionsQuery.error.message}</p>
			{/snippet}
			{#snippet action()}
				<Button variant="secondary" onclick={() => void sessionsQuery.refetch()}>Coba lagi</Button>
			{/snippet}
		</EmptyState>
	{:else if sortedSessions.length === 0}
		<EmptyState title="Tidak ada sesi aktif" />
	{:else}
		<Table>
			<TableHeader>
				<TableRow>
					<TableHead>Perangkat</TableHead>
					<TableHead>IP</TableHead>
					<TableHead>Terakhir dipakai</TableHead>
					<TableHead align="right">Aksi</TableHead>
				</TableRow>
			</TableHeader>
			<TableBody>
				{#each sortedSessions as item (item.id)}
					<TableRow>
						<TableCell>{describeUserAgent(item.userAgent)}</TableCell>
						<TableCell>{item.ip || '-'}</TableCell>
						<TableCell>{formatDateTime(item.lastUsedAt)}</TableCell>
						<TableCell align="right">
							{#if item.isCurrent}
								<Badge tone="info">Sesi ini</Badge>
							{:else}
								<Button
									variant="ghost"
									size="sm"
									aria-label="Putuskan sesi {sessionLabel(item)}"
									onclick={() => openRevoke(item)}
								>
									Putuskan
								</Button>
							{/if}
						</TableCell>
					</TableRow>
				{/each}
			</TableBody>
		</Table>
	{/if}

	<div class="mt-6">
		<Button variant="danger" onclick={() => (logoutAllOpen = true)}>
			Keluar dari semua perangkat
		</Button>
	</div>
</Card>

<ConfirmDialog
	bind:open={revokeOpen}
	title="Putuskan sesi?"
	consequence={revokeTarget
		? `Sesi pada ${sessionLabel(revokeTarget)} akan diputus dan harus masuk kembali.`
		: ''}
	confirmLabel="Putuskan"
	tone="danger"
	onConfirm={handleConfirmRevoke}
/>

<ConfirmDialog
	bind:open={logoutAllOpen}
	title="Keluar dari semua perangkat?"
	consequence="Semua sesi aktif termasuk perangkat ini akan diputus dan kamu harus masuk kembali."
	confirmLabel="Keluar semua"
	tone="danger"
	onConfirm={handleConfirmLogoutAll}
/>
