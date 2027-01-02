<script lang="ts">
	import { untrack } from 'svelte';
	import {
		Alert,
		Button,
		Card,
		DescriptionList,
		FormField,
		TextField,
		Typography
	} from '@seduhan/ui';
	import type { Result, SessionProfile } from '@seduhan/web-core';
	import type { AccountUseCases } from '$features/auth/application/account.use-cases';
	import { useProfileForm } from '$features/auth/presentation/hooks/use-profile-form.svelte';
	import { session } from '$lib/shared/infrastructure/api';

	interface ProfileCardProps {
		useCases?: AccountUseCases;
		profile?: SessionProfile;
		onReloadProfile?: () => Promise<Result<SessionProfile>>;
	}

	let { useCases, profile, onReloadProfile }: ProfileCardProps = $props();

	const currentProfile = $derived(profile ?? session.profile);

	const profileForm = untrack(() =>
		useProfileForm({
			useCases,
			initialName: currentProfile?.user.name ?? '',
			onReloadProfile
		})
	);
	const { form, errors, constraints, enhance, message, submitting } = profileForm;
</script>

<Card>
	{#snippet header()}
		<Typography variant="heading" as="h2">Profil</Typography>
	{/snippet}

	<DescriptionList
		columns={2}
		items={[
			{ label: 'Username', value: currentProfile?.user.username },
			{ label: 'Email', value: currentProfile?.user.email }
		]}
	/>

	<!-- svelte-ignore action_deprecated -->
	<form method="POST" use:enhance class="gap-loose mt-6 flex flex-col" novalidate>
		{#if $message}
			<Alert tone="danger" live>
				{$message}
				{#snippet action()}
					{#if profileForm.profileReloadFailed}
						<Button
							type="button"
							variant="secondary"
							size="sm"
							isLoading={profileForm.reloadingProfile}
							onclick={() => void profileForm.retryReloadProfile()}
						>
							Muat ulang profil
						</Button>
					{:else if profileForm.staleConflict}
						<Button
							type="button"
							variant="secondary"
							size="sm"
							isLoading={profileForm.reloadingProfile}
							onclick={() => void profileForm.reloadStaleProfile()}
						>
							Muat ulang
						</Button>
					{/if}
				{/snippet}
			</Alert>
		{/if}

		<FormField label="Nama" for="profile-name" required error={$errors.name}>
			<TextField
				id="profile-name"
				name="name"
				autocomplete="name"
				bind:value={$form.name}
				invalid={Boolean($errors.name)}
				{...$constraints.name}
			/>
		</FormField>

		<Button
			type="submit"
			variant="primary"
			class="self-start"
			isLoading={$submitting}
			disabled={profileForm.profileReloadFailed}
		>
			Simpan
		</Button>
	</form>
</Card>
