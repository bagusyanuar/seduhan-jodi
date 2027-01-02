<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { AppShell, Button, EmptyState, Header, MockBadge, Sidebar, Spinner } from '@seduhan/ui';
	import { hasActiveMock, ServerError } from '@seduhan/web-core';
	import type { Snippet } from 'svelte';
	import WorkplaceLabel from '$features/company/presentation/components/WorkplaceLabel.svelte';
	import { handlers, session } from '$lib/shared/infrastructure/api';
	import { MOCK_FLAGS } from '$lib/shared/infrastructure/di/mock-config';
	import { resolvePageMeta, visibleNavItems } from '$lib/shared/infrastructure/nav';
	import AppBrand from '$lib/shared/presentation/AppBrand.svelte';
	import PermissionGate from '$lib/shared/presentation/PermissionGate.svelte';

	let { children }: { children: Snippet } = $props();

	let retrying = $state(false);

	const profile = $derived(session.profile);
	const navItems = $derived(visibleNavItems(profile));
	const meta = $derived(resolvePageMeta(page.url.pathname));
	const bootError = $derived(session.bootError);
	const requestId = $derived(bootError instanceof ServerError ? bootError.requestId : null);

	async function handleRetry(): Promise<void> {
		if (retrying) return;
		retrying = true;
		try {
			await handlers.retrySession();
		} finally {
			retrying = false;
		}
	}
</script>

{#if session.status === 'authenticated' && profile}
	{#if profile.user.mustChangePassword}
		<main class="gap-surface flex min-h-dvh flex-col items-center justify-center p-6">
			<div class="flex w-full max-w-md items-center justify-between">
				<AppBrand />
				<Button variant="ghost" onclick={() => void handlers.signOutAndRedirect()}>Keluar</Button>
			</div>
			{@render children()}
		</main>
	{:else}
		<AppShell scrollKey={page.url.pathname}>
			{#snippet sidebar({ collapsed })}
				<Sidebar items={navItems} currentPath={page.url.pathname} {collapsed}>
					{#snippet brand()}
						<AppBrand {collapsed} />
					{/snippet}
				</Sidebar>
			{/snippet}
			{#snippet header()}
				<Header
					title={meta.title}
					breadcrumbs={meta.breadcrumbs}
					user={{ name: profile.user.name, companyName: profile.company.name }}
					onOpenProfile={() => void goto(resolve('/(app)/account'))}
					onChangePassword={() => void goto(resolve('/(app)/account/password'))}
					onLogout={() => void handlers.signOutAndRedirect()}
				>
					{#snippet actions()}
						<WorkplaceLabel />
						<MockBadge active={hasActiveMock(MOCK_FLAGS)} />
					{/snippet}
				</Header>
			{/snippet}
			<PermissionGate {profile} pathname={page.url.pathname}>
				{@render children()}
			</PermissionGate>
		</AppShell>
	{/if}
{:else if session.status === 'unknown' && bootError}
	<main class="flex min-h-dvh items-center justify-center p-6">
		<EmptyState title="Sesi tidak bisa dimuat" class="w-full max-w-md">
			{#snippet description()}
				<p>{bootError.message}</p>
				{#if requestId}
					<p class="text-ink-muted">Kode: {requestId}</p>
				{/if}
			{/snippet}
			{#snippet action()}
				<Button variant="primary" isLoading={retrying} onclick={() => void handleRetry()}>
					Coba lagi
				</Button>
			{/snippet}
		</EmptyState>
	</main>
{:else if session.status === 'unknown'}
	<main class="flex min-h-dvh items-center justify-center p-6">
		<Spinner label="Memuat sesi" />
	</main>
{/if}
