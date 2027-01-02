<script lang="ts">
	import { untrack } from 'svelte';
	import { Alert, Button, Dialog, FormField, TextField } from '@seduhan/ui';
	import {
		roleLookupUseCases,
		type RoleLookupUseCases
	} from '$features/role/application/role-lookup.use-cases';
	import { useRoleLookup } from '$features/role/presentation/hooks/use-role-lookup.svelte';
	import { userUseCases, type UserUseCases } from '../../application/user.use-cases';
	import type { CreatedUser } from '../../domain/user.entity';
	import { useUserForm } from '../hooks/use-user-form.svelte';
	import RoleCheckboxGroup from './RoleCheckboxGroup.svelte';

	interface UserFormDialogProps {
		open: boolean;
		useCases?: UserUseCases;
		roleUseCases?: RoleLookupUseCases;
		onCreated: (created: CreatedUser) => Promise<void> | void;
	}

	let {
		open = $bindable(false),
		useCases,
		roleUseCases,
		onCreated
	}: UserFormDialogProps = $props();

	const roleLookup = useRoleLookup(() => roleUseCases ?? roleLookupUseCases);
	const formHook = useUserForm({
		getUseCases: () => useCases ?? userUseCases,
		onCreated: async (created) => {
			open = false;
			await onCreated(created);
		}
	});

	const { form, errors, constraints, enhance, message, submitting } = formHook;

	$effect(() => {
		if (open) {
			untrack(() => {
				formHook.openCreate();
			});
		}
	});
</script>

<Dialog bind:open title="Tambah user" closeDisabled={$submitting} interactOutsideBehavior="ignore">
	<!-- svelte-ignore action_deprecated -->
	<form id="user-form" use:enhance class="gap-loose flex flex-col" novalidate>
		{#if $message}
			<Alert tone="danger" live>{$message}</Alert>
		{/if}

		<FormField label="Nama" for="user-name" required error={$errors.name}>
			<TextField
				id="user-name"
				name="name"
				bind:value={$form.name}
				invalid={Boolean($errors.name)}
				disabled={$submitting}
				{...$constraints.name}
			/>
		</FormField>

		<FormField label="Username" for="user-username" required error={$errors.username}>
			<TextField
				id="user-username"
				name="username"
				bind:value={$form.username}
				invalid={Boolean($errors.username)}
				disabled={$submitting}
				{...$constraints.username}
			/>
		</FormField>

		<FormField label="Email" for="user-email" hint="Opsional" error={$errors.email}>
			<TextField
				id="user-email"
				name="email"
				type="email"
				bind:value={$form.email}
				invalid={Boolean($errors.email)}
				disabled={$submitting}
				{...$constraints.email}
			/>
		</FormField>

		<RoleCheckboxGroup
			roles={roleLookup.data ?? []}
			selectedIds={$form.roleIds}
			isPending={roleLookup.isPending}
			isError={roleLookup.isError}
			errorMessage={roleLookup.error instanceof Error ? roleLookup.error.message : undefined}
			onRetry={() => void roleLookup.refetch()}
			error={$errors.roleIds?._errors}
			disabled={$submitting}
			onChange={(nextIds: string[]) => {
				form.update((current) => ({ ...current, roleIds: nextIds }));
			}}
		/>
	</form>

	{#snippet footer()}
		<Button type="button" variant="secondary" disabled={$submitting} onclick={() => (open = false)}>
			Batal
		</Button>
		<Button type="submit" form="user-form" variant="primary" isLoading={$submitting}>Simpan</Button>
	{/snippet}
</Dialog>
