<script lang="ts">
	import { Alert, Button, Checkbox, HelperText, Label, Skeleton } from '@seduhan/ui';
	import type { RoleOption } from '$features/role/domain/role-lookup.entity';

	interface RoleCheckboxGroupProps {
		roles: RoleOption[];
		selectedIds: string[];
		isPending: boolean;
		isError: boolean;
		errorMessage?: string;
		onRetry: () => void;
		error?: string[];
		disabled?: boolean;
		onChange: (nextIds: string[]) => void;
	}

	let {
		roles,
		selectedIds,
		isPending,
		isError,
		errorMessage,
		onRetry,
		error,
		disabled = false,
		onChange
	}: RoleCheckboxGroupProps = $props();

	const hasError = $derived(Boolean(error && error.length > 0));

	function toggleRole(roleId: string, checked: boolean): void {
		if (checked) {
			if (!selectedIds.includes(roleId)) {
				onChange([...selectedIds, roleId]);
			}
			return;
		}
		onChange(selectedIds.filter((id) => id !== roleId));
	}
</script>

<fieldset
	aria-describedby={hasError ? 'roles-error' : undefined}
	class="gap-cozy flex flex-col border-0 p-0"
>
	<Label as="legend" required>Role</Label>

	{#if isError}
		<Alert tone="danger" live>
			{errorMessage ?? 'Gagal memuat daftar role.'}
			{#snippet action()}
				<Button type="button" variant="secondary" size="sm" onclick={onRetry}>Coba lagi</Button>
			{/snippet}
		</Alert>
	{:else if isPending}
		<div class="gap-cozy flex flex-col" aria-label="Memuat daftar role">
			<Skeleton class="h-5 w-36" />
			<Skeleton class="h-5 w-44" />
			<Skeleton class="h-5 w-32" />
		</div>
	{:else if roles.length === 0}
		<p class="text-ink-muted text-sm">Belum ada role aktif</p>
	{:else}
		<div class="gap-cozy flex flex-col">
			{#each roles as role (role.id)}
				<Checkbox
					id="role-{role.id}"
					checked={selectedIds.includes(role.id)}
					{disabled}
					aria-invalid={hasError}
					onCheckedChange={(checked) => toggleRole(role.id, checked === true)}
				>
					{role.name}
				</Checkbox>
			{/each}
		</div>
	{/if}

	<HelperText id="roles-error" tone="danger" messages={error} />
</fieldset>
