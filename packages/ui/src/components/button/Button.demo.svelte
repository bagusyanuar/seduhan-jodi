<script lang="ts">
	import Button from './Button.svelte';
	import type { ButtonProps } from './button.types';

	let { label = 'Simpan', ...props }: ButtonProps & { label?: string } = $props();
</script>

<Button {...props}>{label}</Button>
