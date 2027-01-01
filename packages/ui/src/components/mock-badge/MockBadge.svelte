<script module lang="ts">
	import type { BadgeProps } from '../badge';

	export type MockBadgeProps = Omit<BadgeProps, 'tone' | 'children'> & {
		/** True while any MOCK_FLAGS entry of the app is on. */
		active: boolean;
		labels?: { mock: string };
	};
</script>

<script lang="ts">
	import { Badge } from '../badge';

	let { active, labels = { mock: 'Data mock' }, ...rest }: MockBadgeProps = $props();
</script>

{#if active}
	<Badge tone="warning" {...rest}>{labels.mock}</Badge>
{/if}
