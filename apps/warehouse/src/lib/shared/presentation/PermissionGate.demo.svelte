<script lang="ts">
	import type { SessionProfile } from '@seduhan/web-core';
	import PermissionGate from './PermissionGate.svelte';

	let { profile, pathname }: { profile: SessionProfile | null; pathname: string } = $props();
</script>

<PermissionGate {profile} {pathname}>
	<p>Konten terlindungi</p>
</PermissionGate>
