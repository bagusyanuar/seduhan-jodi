<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { RouteError } from '@seduhan/ui';
</script>

<RouteError status={page.status} homeHref={resolve('/(app)')} />
