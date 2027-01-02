<script lang="ts">
	import { page } from '$app/state';
	import RouteError from '$lib/shared/presentation/RouteError.svelte';
</script>

<RouteError status={page.status} />
