<script lang="ts">
	import { untrack } from 'svelte';
	import { Alert, Button, Card, FormField, TextField, Textarea, Typography } from '@seduhan/ui';
	import type { Result, SessionProfile } from '@seduhan/web-core';
	import type { CompanyUseCases } from '$features/company/application/company.use-cases';
	import type { Company } from '$features/company/domain/company.entity';
	import { useCompanyProfileForm } from '$features/company/presentation/hooks/use-company-profile-form.svelte';

	interface CompanyProfileCardProps {
		company: Company;
		useCases?: CompanyUseCases;
		onReloadProfile?: () => Promise<Result<SessionProfile>>;
		onRefetchCompany?: () => Promise<Result<Company>>;
	}

	let { company, useCases, onReloadProfile, onRefetchCompany }: CompanyProfileCardProps = $props();

	const profileForm = untrack(() =>
		useCompanyProfileForm({
			useCases,
			initialCompany: company,
			onReloadProfile,
			onRefetchCompany
		})
	);
	const { form, errors, constraints, enhance, message, submitting } = profileForm;
</script>

<Card>
	{#snippet header()}
		<Typography variant="heading" as="h2">Profil</Typography>
	{/snippet}

	<!-- svelte-ignore action_deprecated -->
	<form method="POST" use:enhance class="gap-loose flex flex-col" novalidate>
		{#if $message}
			<Alert tone="danger" live>
				{$message}
				{#snippet action()}
					{#if profileForm.profileReloadFailed}
						<Button
							type="button"
							variant="secondary"
							size="sm"
							isLoading={profileForm.reloading}
							onclick={() => void profileForm.retryReloadProfile()}
						>
							Muat ulang sesi
						</Button>
					{:else if profileForm.staleConflict}
						<Button
							type="button"
							variant="secondary"
							size="sm"
							isLoading={profileForm.reloading}
							onclick={() => void profileForm.reloadStale()}
						>
							Muat ulang
						</Button>
					{/if}
				{/snippet}
			</Alert>
		{/if}

		<FormField label="Nama company" for="company-name" required error={$errors.name}>
			<TextField
				id="company-name"
				name="name"
				bind:value={$form.name}
				invalid={Boolean($errors.name)}
				{...$constraints.name}
			/>
		</FormField>

		<FormField
			label="Nama badan usaha"
			for="company-legal-name"
			hint={$form.legalName.trim() === '' ? 'Belum diisi' : undefined}
			error={$errors.legalName}
		>
			<TextField
				id="company-legal-name"
				name="legalName"
				bind:value={$form.legalName}
				invalid={Boolean($errors.legalName)}
				{...$constraints.legalName}
			/>
		</FormField>

		<FormField
			label="Alamat"
			for="company-address"
			hint={$form.address.trim() === '' ? 'Belum diisi' : undefined}
			error={$errors.address}
		>
			<Textarea
				id="company-address"
				name="address"
				rows={3}
				bind:value={$form.address}
				invalid={Boolean($errors.address)}
				{...$constraints.address}
			/>
		</FormField>

		<div class="gap-loose grid grid-cols-1 sm:grid-cols-2">
			<FormField
				label="Kota"
				for="company-city"
				hint={$form.city.trim() === '' ? 'Belum diisi' : undefined}
				error={$errors.city}
			>
				<TextField
					id="company-city"
					name="city"
					bind:value={$form.city}
					invalid={Boolean($errors.city)}
					{...$constraints.city}
				/>
			</FormField>

			<FormField
				label="Kode pos"
				for="company-postal-code"
				hint={$form.postalCode.trim() === '' ? 'Belum diisi' : undefined}
				error={$errors.postalCode}
			>
				<TextField
					id="company-postal-code"
					name="postalCode"
					bind:value={$form.postalCode}
					invalid={Boolean($errors.postalCode)}
					{...$constraints.postalCode}
				/>
			</FormField>
		</div>

		<div class="gap-loose grid grid-cols-1 sm:grid-cols-2">
			<FormField
				label="Telepon"
				for="company-phone"
				hint={$form.phone.trim() === '' ? 'Belum diisi' : undefined}
				error={$errors.phone}
			>
				<TextField
					id="company-phone"
					name="phone"
					bind:value={$form.phone}
					invalid={Boolean($errors.phone)}
					{...$constraints.phone}
				/>
			</FormField>

			<FormField
				label="Email"
				for="company-email"
				hint={$form.email.trim() === '' ? 'Belum diisi' : undefined}
				error={$errors.email}
			>
				<TextField
					id="company-email"
					name="email"
					type="email"
					bind:value={$form.email}
					invalid={Boolean($errors.email)}
					{...$constraints.email}
				/>
			</FormField>
		</div>

		<FormField
			label="NPWP"
			for="company-npwp"
			hint={company.tax.isPkp
				? 'NPWP tidak dapat diubah saat status PKP aktif.'
				: $form.npwp.trim() === ''
					? 'Belum diisi'
					: undefined}
			error={$errors.npwp}
		>
			<TextField
				id="company-npwp"
				name="npwp"
				readonly={company.tax.isPkp}
				bind:value={$form.npwp}
				invalid={Boolean($errors.npwp)}
				{...$constraints.npwp}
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
