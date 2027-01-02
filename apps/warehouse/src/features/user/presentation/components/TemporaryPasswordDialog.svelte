<script lang="ts">
	import { Alert, Button, Dialog, FormField, TextField, toast } from '@seduhan/ui';

	interface TemporaryPasswordDialogProps {
		open: boolean;
		userName: string;
		username: string;
		temporaryPassword: string;
		onClose: () => void;
	}

	let {
		open = $bindable(false),
		userName,
		username,
		temporaryPassword,
		onClose
	}: TemporaryPasswordDialogProps = $props();

	async function copyPassword(): Promise<void> {
		try {
			await navigator.clipboard.writeText(temporaryPassword);
			toast.success('Password disalin');
		} catch {
			toast.error('Gagal menyalin. Salin password secara manual.');
		}
	}

	function handleDone(): void {
		open = false;
		onClose();
	}
</script>

<Dialog
	bind:open
	title="Password sementara"
	escapeKeydownBehavior="ignore"
	interactOutsideBehavior="ignore"
	onOpenChange={(nextOpen) => {
		if (!nextOpen) {
			onClose();
		}
	}}
>
	<div class="gap-loose flex flex-col">
		<div class="gap-tight flex flex-col">
			<p class="text-ink font-medium">{userName}</p>
			<p class="text-ink-muted text-sm">{username}</p>
		</div>

		<FormField label="Password sementara" for="temporary-password">
			<div class="gap-cozy flex items-center">
				<TextField id="temporary-password" value={temporaryPassword} readonly class="flex-1" />
				<Button type="button" variant="secondary" onclick={copyPassword}>Salin</Button>
			</div>
		</FormField>

		<Alert tone="warning">
			Password ini hanya ditampilkan sekali dan tidak dapat dilihat lagi setelah dialog ditutup.
			User wajib mengganti password saat login pertama.
		</Alert>
	</div>

	{#snippet footer()}
		<Button type="button" variant="primary" onclick={handleDone}>Selesai</Button>
	{/snippet}
</Dialog>
