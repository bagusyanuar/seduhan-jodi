<script lang="ts">
	import { Badge, Card, Typography } from '@seduhan/ui';
	import { can } from '@seduhan/web-core';
	import { session } from '$lib/shared/infrastructure/api';
	import { SETTINGS_SECTIONS } from '$lib/shared/infrastructure/nav';

	const sections = $derived(
		SETTINGS_SECTIONS.filter((section) => can(session.profile, section.permission))
	);
</script>

<section aria-labelledby="settings-heading" class="gap-loose flex flex-col">
	<Typography variant="heading" id="settings-heading" class="sr-only">Menu pengaturan</Typography>
	<ul class="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
		{#each sections as section (section.href)}
			<li>
				{#if section.available}
					<!-- eslint-disable svelte/no-navigation-without-resolve -->
					<a
						href={section.href}
						class="focus-visible:ring-focus-ring focus-visible:ring-offset-canvas block rounded-lg focus-visible:ring-2 focus-visible:ring-offset-2 focus-visible:outline-none"
					>
						<Card class="hover:bg-surface-muted h-full transition-colors">
							<Typography variant="subheading">{section.label}</Typography>
							<Typography variant="muted">{section.description}</Typography>
						</Card>
					</a>
					<!-- eslint-enable svelte/no-navigation-without-resolve -->
				{:else}
					<Card class="h-full opacity-60" aria-disabled="true">
						<div class="gap-cozy flex items-center">
							<Typography variant="subheading">{section.label}</Typography>
							<Badge>Segera</Badge>
						</div>
						<Typography variant="muted">{section.description}</Typography>
					</Card>
				{/if}
			</li>
		{/each}
	</ul>
</section>
