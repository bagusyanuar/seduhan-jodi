<script lang="ts">
	import type { Result, SessionProfile } from '@seduhan/web-core';
	import type { AccountUseCases } from '$features/auth/application/account.use-cases';
	import ProfileCard from '$features/auth/presentation/components/ProfileCard.svelte';
	import SessionsCard from '$features/auth/presentation/components/SessionsCard.svelte';

	interface AccountPageProps {
		useCases?: AccountUseCases;
		profile?: SessionProfile;
		onReloadProfile?: () => Promise<Result<SessionProfile>>;
		onEndSession?: () => void;
		onClearQuery?: () => void;
		onNavigateLogin?: () => Promise<void> | void;
	}

	let {
		useCases,
		profile,
		onReloadProfile,
		onEndSession,
		onClearQuery,
		onNavigateLogin
	}: AccountPageProps = $props();
</script>

<div class="gap-surface flex flex-col">
	<ProfileCard {useCases} {profile} {onReloadProfile} />
	<SessionsCard {useCases} {onEndSession} {onClearQuery} {onNavigateLogin} />
</div>
