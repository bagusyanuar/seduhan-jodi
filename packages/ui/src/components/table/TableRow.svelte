<script module lang="ts">
	export type { TableRowProps } from './table.types';
</script>

<script lang="ts">
	import { cn } from '../../utils/cn';
	import type { TableRowProps } from './table.types';
	import { TABLE_ROW } from './table.variants';

	let { class: className, children, ...rest }: TableRowProps = $props();
</script>

<tr {...rest} class={cn(TABLE_ROW, className)}>
	{@render children?.()}
</tr>
