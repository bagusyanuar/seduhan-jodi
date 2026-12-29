<script module lang="ts">
	import type { TextFieldProps } from '../text-field/text-field.types';

	export type PasswordFieldProps = Omit<TextFieldProps, 'type' | 'suffix'> & {
		labels?: { show?: string; hide?: string };
	};
</script>

<script lang="ts">
	import IconEye from '~icons/lucide/eye';
	import IconEyeOff from '~icons/lucide/eye-off';
	import { cn } from '../../utils/cn';
	import { DISABLED_STATE, INSET_FOCUS_RING } from '../../utils/interactive';
	import TextField from '../text-field/TextField.svelte';

	let { value = $bindable(), labels, disabled, ...rest }: PasswordFieldProps = $props();

	let visible = $state(false);
	const showLabel = $derived(labels?.show ?? 'Tampilkan password');
	const hideLabel = $derived(labels?.hide ?? 'Sembunyikan password');
</script>

<TextField bind:value type={visible ? 'text' : 'password'} {disabled} {...rest}>
	{#snippet suffix()}
		<button
			type="button"
			class={cn(
				'text-ink-muted not-disabled:hover:bg-surface-muted not-disabled:hover:text-ink -mr-3 inline-flex size-8 cursor-pointer items-center justify-center rounded-md transition-colors',
				INSET_FOCUS_RING,
				DISABLED_STATE
			)}
			aria-label={visible ? hideLabel : showLabel}
			aria-pressed={visible}
			{disabled}
			onclick={() => (visible = !visible)}
		>
			{#if visible}
				<IconEyeOff class="size-4" aria-hidden="true" />
			{:else}
				<IconEye class="size-4" aria-hidden="true" />
			{/if}
		</button>
	{/snippet}
</TextField>
