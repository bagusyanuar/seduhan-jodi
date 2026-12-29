<script module lang="ts">
	import type { HTMLAttributes } from 'svelte/elements';

	/** Size comes from the caller through `class` (for example `h-9 w-full`). */
	export type SkeletonProps = Omit<HTMLAttributes<HTMLDivElement>, 'children'>;
</script>

<script lang="ts">
	import { cn } from '../../utils/cn';

	let { class: className, ...rest }: SkeletonProps = $props();
</script>

<div
	aria-hidden="true"
	class={cn('bg-surface-muted animate-pulse rounded-md', className)}
	{...rest}
></div>
