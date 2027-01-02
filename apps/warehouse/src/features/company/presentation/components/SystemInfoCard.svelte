<script lang="ts">
	import { Card, DescriptionList, Typography } from '@seduhan/ui';
	import type { Company } from '$features/company/domain/company.entity';

	interface SystemInfoCardProps {
		company: Pick<Company, 'timezone' | 'currency'>;
	}

	let { company }: SystemInfoCardProps = $props();
</script>

<Card>
	{#snippet header()}
		<Typography variant="heading" as="h2">Info sistem</Typography>
	{/snippet}

	<DescriptionList
		columns={2}
		items={[
			{ label: 'Zona waktu', value: company.timezone },
			{ label: 'Mata uang', value: company.currency }
		]}
	/>
</Card>
