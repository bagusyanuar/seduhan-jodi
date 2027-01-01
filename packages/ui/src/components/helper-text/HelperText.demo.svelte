<script lang="ts">
	import HelperText from './HelperText.svelte';
	import type { HelperTextProps } from './helper-text.types';

	let {
		text = 'Petunjuk pengisian',
		...props
	}: Omit<HelperTextProps, 'children'> & { text?: string } = $props();
</script>

{#if props.tone === 'danger'}
	<HelperText {...props} />
{:else}
	<HelperText {...props}>{text}</HelperText>
{/if}
