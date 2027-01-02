<script lang="ts">
	import { untrack } from 'svelte';
	import { Alert, Button, Card, FormField, TextField, Textarea, Typography } from '@seduhan/ui';
	import type { Result } from '@seduhan/web-core';
	import type { CompanyUseCases } from '$features/company/application/company.use-cases';
	import type { Warehouse } from '$features/company/domain/company.entity';
	import { useWarehouseForm } from '$features/company/presentation/hooks/use-warehouse-form.svelte';

	interface WarehouseCardProps {
		warehouse: Warehouse;
		useCases?: CompanyUseCases;
		onRefetchWarehouse?: () => Promise<Result<Warehouse | null>>;
	}

	let { warehouse, useCases, onRefetchWarehouse }: WarehouseCardProps = $props();

	const warehouseForm = untrack(() =>
		useWarehouseForm({
			useCases,
			initialWarehouse: warehouse,
			onRefetchWarehouse
		})
	);
	const { form, errors, constraints, enhance, message, submitting } = warehouseForm;
</script>

<Card>
	{#snippet header()}
		<Typography variant="heading" as="h2">Gudang</Typography>
	{/snippet}

	<!-- svelte-ignore action_deprecated -->
	<form method="POST" use:enhance class="gap-loose flex flex-col" novalidate>
		{#if $message}
			<Alert tone="danger" live>
				{$message}
				{#snippet action()}
					{#if warehouseForm.staleConflict}
						<Button
							type="button"
							variant="secondary"
							size="sm"
							isLoading={warehouseForm.reloading}
							onclick={() => void warehouseForm.reloadStale()}
						>
							Muat ulang
						</Button>
					{/if}
				{/snippet}
			</Alert>
		{/if}

		<div class="gap-loose grid grid-cols-1 sm:grid-cols-2">
			<FormField label="Kode gudang" for="warehouse-code" required error={$errors.code}>
				<TextField
					id="warehouse-code"
					name="code"
					bind:value={$form.code}
					invalid={Boolean($errors.code)}
					{...$constraints.code}
				/>
			</FormField>

			<FormField label="Nama gudang" for="warehouse-name" required error={$errors.name}>
				<TextField
					id="warehouse-name"
					name="name"
					bind:value={$form.name}
					invalid={Boolean($errors.name)}
					{...$constraints.name}
				/>
			</FormField>
		</div>

		<FormField
			label="Alamat"
			for="warehouse-address"
			hint={$form.address.trim() === '' ? 'Belum diisi' : undefined}
			error={$errors.address}
		>
			<Textarea
				id="warehouse-address"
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
				for="warehouse-city"
				hint={$form.city.trim() === '' ? 'Belum diisi' : undefined}
				error={$errors.city}
			>
				<TextField
					id="warehouse-city"
					name="city"
					bind:value={$form.city}
					invalid={Boolean($errors.city)}
					{...$constraints.city}
				/>
			</FormField>

			<FormField
				label="Kode pos"
				for="warehouse-postal-code"
				hint={$form.postalCode.trim() === '' ? 'Belum diisi' : undefined}
				error={$errors.postalCode}
			>
				<TextField
					id="warehouse-postal-code"
					name="postalCode"
					bind:value={$form.postalCode}
					invalid={Boolean($errors.postalCode)}
					{...$constraints.postalCode}
				/>
			</FormField>
		</div>

		<FormField
			label="Telepon"
			for="warehouse-phone"
			hint={$form.phone.trim() === '' ? 'Belum diisi' : undefined}
			error={$errors.phone}
		>
			<TextField
				id="warehouse-phone"
				name="phone"
				bind:value={$form.phone}
				invalid={Boolean($errors.phone)}
				{...$constraints.phone}
			/>
		</FormField>

		<Button type="submit" variant="primary" class="self-start" isLoading={$submitting}>
			Simpan
		</Button>
	</form>
</Card>
