<script lang="ts">
	import { untrack } from 'svelte';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { Alert, Button, Card, FormField, PasswordField, Typography } from '@seduhan/ui';
	import type { Result, SessionProfile } from '@seduhan/web-core';
	import type { CredentialUseCases } from '$features/auth/application/credential.use-cases';
	import { useChangePasswordForm } from '$features/auth/presentation/hooks/use-change-password-form.svelte';
	import { session } from '$lib/shared/infrastructure/api';

	interface ChangePasswordPageProps {
		useCases?: CredentialUseCases;
		isForced?: () => boolean;
		onReloadProfile?: () => Promise<Result<SessionProfile>>;
		onSuccess?: (wasForced: boolean) => Promise<void> | void;
	}

	let { useCases, isForced, onReloadProfile, onSuccess }: ChangePasswordPageProps = $props();

	const forced = $derived(isForced?.() ?? Boolean(session.profile?.user.mustChangePassword));

	const passwordForm = untrack(() =>
		useChangePasswordForm({
			useCases,
			isForced,
			onReloadProfile,
			onSuccess:
				onSuccess ??
				(async (wasForced) => {
					if (wasForced) {
						await goto(resolve('/(app)'));
					}
				})
		})
	);
	const { form, errors, constraints, enhance, message, submitting } = passwordForm;
</script>

<Card class="w-full max-w-md">
	{#snippet header()}
		<Typography variant="heading" as={forced ? 'h1' : 'h2'}>Ganti password</Typography>
	{/snippet}
	<!-- svelte-ignore action_deprecated -->
	<form method="POST" use:enhance class="gap-loose flex flex-col" novalidate>
		{#if $message}
			<Alert tone="danger" live>
				{$message}
				{#snippet action()}
					{#if passwordForm.profileReloadFailed}
						<Button
							type="button"
							variant="secondary"
							size="sm"
							isLoading={passwordForm.reloadingProfile}
							onclick={() => void passwordForm.retryReloadProfile()}
						>
							Muat ulang profil
						</Button>
					{/if}
				{/snippet}
			</Alert>
		{/if}

		<FormField
			label="Password saat ini"
			for="current-password"
			required
			error={$errors.currentPassword}
		>
			<PasswordField
				id="current-password"
				name="currentPassword"
				autocomplete="current-password"
				bind:value={$form.currentPassword}
				invalid={Boolean($errors.currentPassword)}
				{...$constraints.currentPassword}
			/>
		</FormField>

		<FormField
			label="Password baru"
			for="new-password"
			required
			hint="Minimal 8 karakter (maksimal 72 byte), minimal 1 huruf besar, 1 angka, dan 1 karakter khusus."
			error={$errors.newPassword}
		>
			<PasswordField
				id="new-password"
				name="newPassword"
				autocomplete="new-password"
				bind:value={$form.newPassword}
				invalid={Boolean($errors.newPassword)}
				{...$constraints.newPassword}
			/>
		</FormField>

		<FormField
			label="Konfirmasi password baru"
			for="confirm-password"
			required
			error={$errors.confirmPassword}
		>
			<PasswordField
				id="confirm-password"
				name="confirmPassword"
				autocomplete="new-password"
				bind:value={$form.confirmPassword}
				invalid={Boolean($errors.confirmPassword)}
				{...$constraints.confirmPassword}
			/>
		</FormField>

		<Button
			type="submit"
			variant="primary"
			isLoading={$submitting}
			disabled={passwordForm.profileReloadFailed}
		>
			Simpan
		</Button>
	</form>
</Card>
