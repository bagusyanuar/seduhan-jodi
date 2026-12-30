<script module lang="ts">
	export type { TableBodyProps } from './table.types';
</script>

<script lang="ts">
	import { cn } from '../../utils/cn';
	import type { TableBodyProps } from './table.types';

	let { class: className, children, ...rest }: TableBodyProps = $props();
</script>

<tbody {...rest} class={cn(className)}>
	{@render children?.()}
</tbody>
