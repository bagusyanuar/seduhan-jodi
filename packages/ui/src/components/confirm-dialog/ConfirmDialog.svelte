<script module lang="ts">
	export type { ConfirmDialogProps } from './confirm-dialog.types';
</script>

<script lang="ts">
	import { Button } from '../button';
	import Dialog from '../dialog/Dialog.svelte';
	import type { ConfirmDialogProps } from './confirm-dialog.types';

	let {
		open = $bindable(false),
		title,
		consequence,
		confirmLabel,
		tone = 'default',
		isLoading = false,
		onConfirm,
		onOpenChange,
		labels,
		...rest
	}: ConfirmDialogProps = $props();

	/** True while an async onConfirm runs, so a second click cannot confirm twice. */
	let pending = $state(false);
	const busy = $derived(isLoading || pending);

	function close(): void {
		open = false;
		onOpenChange?.(false);
	}

	async function confirm(): Promise<void> {
		if (busy) return;
		pending = true;
		try {
			await onConfirm();
			close();
		} catch {
			// The caller reports the error (mutation onError); the dialog stays open for a retry.
		} finally {
			pending = false;
		}
	}
</script>

<Dialog
	{...rest}
	bind:open
	{title}
	description={consequence}
	size="sm"
	labels={{ close: labels?.close }}
	{onOpenChange}
	closeDisabled={busy}
	escapeKeydownBehavior={busy ? 'ignore' : 'close'}
	interactOutsideBehavior={busy ? 'ignore' : 'close'}
>
	{#snippet footer()}
		<Button disabled={busy} onclick={close}>{labels?.cancel ?? 'Batal'}</Button>
		<Button variant={tone === 'danger' ? 'danger' : 'primary'} isLoading={busy} onclick={confirm}>
			{confirmLabel}
		</Button>
	{/snippet}
</Dialog>
