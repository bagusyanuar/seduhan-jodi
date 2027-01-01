<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { Button, Card, Typography } from '@seduhan/ui';
	import { safeRedirectTarget } from '@seduhan/web-core';
	import { loginWithMock } from '$features/auth/application/auth.container';
	import { session } from '$lib/shared/infrastructure/api';
	import AppBrand from '$lib/shared/presentation/AppBrand.svelte';

	let isSubmitting = $state(false);
	let errorMessage = $state<string | null>(null);

	async function signIn(): Promise<void> {
		isSubmitting = true;
		errorMessage = null;
		try {
			const result = await loginWithMock(session);
			if (!result.success) {
				errorMessage = result.error.message;
				return;
			}
			const target = safeRedirectTarget(page.url.searchParams.get('redirectTo'), location.origin);
			// The target passed `safeRedirectTarget`: a same-origin path, never an external URL.
			// eslint-disable-next-line svelte/no-navigation-without-resolve
			await goto(target);
		} finally {
			isSubmitting = false;
		}
	}
</script>

<main class="gap-surface flex min-h-dvh flex-col items-center justify-center p-6">
	<AppBrand />
	<Card class="w-full max-w-sm">
		{#snippet header()}
			<Typography variant="heading" as="h1">Masuk</Typography>
		{/snippet}
		<div class="gap-loose flex flex-col">
			<Typography variant="muted">Layar login sebenarnya dibuat di epic #78.</Typography>
			{#if errorMessage}
				<p role="alert" class="text-danger-text text-sm">{errorMessage}</p>
			{/if}
			<Button variant="primary" isLoading={isSubmitting} onclick={signIn}>Masuk (mock)</Button>
		</div>
	</Card>
</main>
