<script module lang="ts">
	export type { TableHeaderProps } from './table.types';
</script>

<script lang="ts">
	import { cn } from '../../utils/cn';
	import type { TableHeaderProps } from './table.types';
	import { tableHeaderVariants } from './table.variants';

	let { sticky = false, class: className, children, ...rest }: TableHeaderProps = $props();
</script>

<thead {...rest} class={cn(tableHeaderVariants({ sticky }), className)}>
	{@render children?.()}
</thead>
