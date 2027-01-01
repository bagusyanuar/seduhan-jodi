<script lang="ts">
	import { asset } from '$app/paths';
	import { APP_NAME } from '$lib/shared/infrastructure/brand';
</script>

<span class="gap-cozy flex items-center">
	<!-- Placeholder logo until the client provides one (WF-Q1). -->
	<img src={asset('logo.svg')} alt="" aria-hidden="true" class="size-8 shrink-0 rounded-md" />
	<span class="text-ink text-base font-semibold tracking-tight">{APP_NAME}</span>
</span>
