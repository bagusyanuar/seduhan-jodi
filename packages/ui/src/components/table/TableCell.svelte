<script module lang="ts">
	export type { TableCellProps } from './table.types';
</script>

<script lang="ts">
	import { cn } from '../../utils/cn';
	import type { TableCellProps } from './table.types';
	import { tableCellVariants } from './table.variants';

	let { align, numeric, class: className, children, ...rest }: TableCellProps = $props();
</script>

<td {...rest} class={cn(tableCellVariants({ align, numeric }), className)}>
	{@render children?.()}
</td>
