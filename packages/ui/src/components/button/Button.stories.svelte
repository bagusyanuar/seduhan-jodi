<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import { fn } from 'storybook/test';
	import IconPlus from '~icons/lucide/plus';
	import Button from './Button.svelte';
	import type { ButtonProps } from './button.types';

	const { Story } = defineMeta({
		title: 'Komponen/Button',
		component: Button,
		render: template,
		args: { variant: 'secondary', size: 'md', isLoading: false, disabled: false, onclick: fn() },
		argTypes: {
			variant: { control: 'select', options: ['primary', 'secondary', 'ghost', 'danger'] },
			size: { control: 'select', options: ['sm', 'md', 'icon'] },
			isLoading: { control: 'boolean' },
			disabled: { control: 'boolean' },
			href: { control: 'text' },
			type: { control: 'select', options: ['button', 'submit', 'reset'] }
		}
	});
</script>

{#snippet template(args: ButtonProps)}
	<Button {...args}>Simpan</Button>
{/snippet}

<Story name="Playground" />
<Story name="Primary" args={{ variant: 'primary' }} />
<Story name="Ghost" args={{ variant: 'ghost' }} />
<Story name="Danger" args={{ variant: 'danger' }} />
<Story name="Small" args={{ size: 'sm' }} />
<Story name="Disabled" args={{ variant: 'primary', disabled: true }} />
<Story name="Loading" args={{ variant: 'primary', isLoading: true }} />
<Story name="Icon" args={{ size: 'icon', variant: 'ghost' }}>
	{#snippet template(args: ButtonProps)}
		<Button {...args} aria-label="Tambah"><IconPlus class="size-4" aria-hidden="true" /></Button>
	{/snippet}
</Story>
<Story name="Gelap" args={{ variant: 'primary' }} globals={{ theme: 'Gelap' }} />
<Story name="Danger gelap" args={{ variant: 'danger' }} globals={{ theme: 'Gelap' }} />
