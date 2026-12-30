<script module lang="ts">
	export type { TableHeadProps } from './table.types';
</script>

<script lang="ts">
	import { cn } from '../../utils/cn';
	import type { TableHeadProps } from './table.types';
	import { tableHeadVariants } from './table.variants';

	let { align, numeric, class: className, children, ...rest }: TableHeadProps = $props();
</script>

<th scope="col" {...rest} class={cn(tableHeadVariants({ align, numeric }), className)}>
	{@render children?.()}
</th>
