<script module lang="ts">
	export type { TableProps } from './table.types';
</script>

<script lang="ts">
	import { cn } from '../../utils/cn';
	import type { TableProps } from './table.types';
	import { TABLE, TABLE_CONTAINER } from './table.variants';

	let { class: className, children, ...rest }: TableProps = $props();
</script>

<div class={cn(TABLE_CONTAINER, className)}>
	<table {...rest} class={TABLE}>
		{@render children?.()}
	</table>
</div>
