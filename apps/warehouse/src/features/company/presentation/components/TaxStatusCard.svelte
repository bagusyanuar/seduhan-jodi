<script lang="ts">
	import { Card, DescriptionList, HelperText, Switch, Typography } from '@seduhan/ui';
	import { formatDate } from '@seduhan/web-core';
	import type { TaxStatus } from '$features/company/domain/company.entity';

	interface TaxStatusCardProps {
		tax: TaxStatus;
	}

	let { tax }: TaxStatusCardProps = $props();

	const helperMessage = $derived(
		tax.locked
			? 'Status PKP bisa diubah setelah fitur pajak tersedia.'
			: 'Form perubahan status PKP belum tersedia.'
	);
</script>

<Card>
	{#snippet header()}
		<Typography variant="heading" as="h2">Pajak</Typography>
	{/snippet}

	<div class="gap-loose flex flex-col">
		<DescriptionList
			columns={2}
			items={[
				{ label: 'Status', value: tax.isPkp ? 'PKP' : 'Bukan PKP' },
				{
					label: 'Tanggal pengukuhan',
					value: tax.pkpSince ? formatDate(tax.pkpSince) : null
				}
			]}
		/>

		<div class="gap-tight flex flex-col">
			<Switch checked={tax.isPkp} disabled aria-describedby="tax-pkp-hint">
				Pengusaha Kena Pajak
			</Switch>
			<HelperText id="tax-pkp-hint">{helperMessage}</HelperText>
		</div>
	</div>
</Card>
