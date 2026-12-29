<script module lang="ts">
	import type { HTMLAttributes } from 'svelte/elements';

	export type SpinnerProps = Omit<HTMLAttributes<HTMLSpanElement>, 'children'> & {
		size?: 'sm' | 'md';
		/** Text read by screen readers. */
		label?: string;
	};
</script>

<script lang="ts">
	import IconLoader from '~icons/lucide/loader-circle';
	import { cn } from '../../utils/cn';

	let { size = 'md', label = 'Memuat', class: className, ...rest }: SpinnerProps = $props();
</script>

<span role="status" class={cn('inline-flex items-center', className)} {...rest}>
	<IconLoader class={cn('animate-spin', size === 'sm' ? 'size-4' : 'size-5')} aria-hidden="true" />
	<span class="sr-only">{label}</span>
</span>
