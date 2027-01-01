<script module lang="ts">
	import type { UserStatus } from '../../../domain/user.entity';

	export interface UserStatusBadgeProps {
		status: UserStatus;
	}
</script>

<script lang="ts">
	import { Badge } from '@seduhan/ui';

	let { status }: UserStatusBadgeProps = $props();
</script>

<Badge tone={status === 'active' ? 'success' : 'neutral'}>
	{status === 'active' ? 'Aktif' : 'Nonaktif'}
</Badge>
