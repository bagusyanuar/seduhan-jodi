<script lang="ts">
	import Alert from './Alert.svelte';
	import type { AlertTone } from './alert.types';

	let {
		tone = 'info',
		title = 'Judul',
		body = 'Isi pesan',
		live = false,
		dismissible = false,
		onDismiss
	}: {
		tone?: AlertTone;
		title?: string;
		body?: string;
		live?: boolean;
		dismissible?: boolean;
		onDismiss?: () => void;
	} = $props();
</script>

<Alert {tone} {title} {live} onDismiss={dismissible ? (onDismiss ?? (() => {})) : undefined}>
	{body}
</Alert>
