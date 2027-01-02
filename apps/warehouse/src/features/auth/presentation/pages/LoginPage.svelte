<script lang="ts">
	import { untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import {
		Alert,
		Button,
		Card,
		FormField,
		PasswordField,
		TextField,
		Typography
	} from '@seduhan/ui';
	import { safeRedirectTarget, type Result, type SessionProfile } from '@seduhan/web-core';
	import type { CredentialUseCases } from '$features/auth/application/credential.use-cases';
	import { useLoginForm } from '$features/auth/presentation/hooks/use-login-form.svelte';
	import AppBrand from '$lib/shared/presentation/AppBrand.svelte';

	interface LoginPageProps {
		useCases?: CredentialUseCases;
		onSignIn?: (accessToken: string) => Promise<Result<SessionProfile>>;
		onSuccess?: () => Promise<void> | void;
	}

	let { useCases, onSignIn, onSuccess }: LoginPageProps = $props();

	const { form, errors, constraints, enhance, message, submitting } = untrack(() =>
		useLoginForm({
			useCases,
			onSignIn,
			onSuccess:
				onSuccess ??
				(async () => {
					const target = safeRedirectTarget(
						page.url.searchParams.get('redirectTo'),
						location.origin
					);
					// The target passed `safeRedirectTarget`: a same-origin path, never an external URL.
					// eslint-disable-next-line svelte/no-navigation-without-resolve
					await goto(target);
				})
		})
	);
</script>

<main class="gap-surface flex min-h-dvh flex-col items-center justify-center p-6">
	<AppBrand />
	<Card class="w-full max-w-sm">
		{#snippet header()}
			<Typography variant="heading" as="h1">Masuk</Typography>
		{/snippet}
		<!-- svelte-ignore action_deprecated -->
		<form method="POST" use:enhance class="gap-loose flex flex-col" novalidate>
			{#if $message}
				<Alert tone="danger" live>{$message}</Alert>
			{/if}

			<FormField label="Username atau email" for="identifier" required error={$errors.identifier}>
				<TextField
					id="identifier"
					name="identifier"
					autocomplete="username"
					bind:value={$form.identifier}
					invalid={Boolean($errors.identifier)}
					{...$constraints.identifier}
				/>
			</FormField>

			<FormField label="Password" for="password" required error={$errors.password}>
				<PasswordField
					id="password"
					name="password"
					autocomplete="current-password"
					bind:value={$form.password}
					invalid={Boolean($errors.password)}
					{...$constraints.password}
				/>
			</FormField>

			<Button type="submit" variant="primary" isLoading={$submitting}>Masuk</Button>
		</form>
	</Card>
</main>
