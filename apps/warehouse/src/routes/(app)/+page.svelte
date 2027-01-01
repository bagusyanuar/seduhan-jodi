<script lang="ts">
	import { Typography } from '@seduhan/ui';
	import { session } from '$lib/shared/infrastructure/api';
</script>

<!-- The Header holds the page's h1; blocks of the page start at h2. -->
<Typography variant="heading">Selamat datang, {session.profile?.user.name ?? ''}</Typography>
