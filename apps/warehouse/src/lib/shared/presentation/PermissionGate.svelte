<script module lang="ts">
	import type { SessionProfile } from '@seduhan/web-core';
	import type { Snippet } from 'svelte';

	export interface PermissionGateProps {
		profile: SessionProfile | null;
		pathname: string;
		children: Snippet;
	}
</script>

<script lang="ts">
	import { resolve } from '$app/paths';
	import { ForbiddenState } from '@seduhan/ui';
	import { canViewPage } from '$lib/shared/infrastructure/nav';

	let { profile, pathname, children }: PermissionGateProps = $props();

	const allowed = $derived(canViewPage(profile, pathname));
</script>

{#if allowed}
	{@render children()}
{:else}
	<ForbiddenState homeHref={resolve('/(app)')} />
{/if}
