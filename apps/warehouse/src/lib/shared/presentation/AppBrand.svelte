<script lang="ts">
	import { APP_NAME } from '$lib/shared/infrastructure/brand';
</script>

<span class="gap-cozy flex items-center">
	<!-- A letter box stands in for the logo until the client provides one (WF-Q1). -->
	<span
		aria-hidden="true"
		class="bg-brand-solid text-brand-fg flex size-8 shrink-0 items-center justify-center rounded-md text-sm font-semibold"
	>
		W
	</span>
	<span class="text-ink text-base font-semibold tracking-tight">{APP_NAME}</span>
</span>
