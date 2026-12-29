<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import PasswordField, { type PasswordFieldProps } from './PasswordField.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/PasswordField',
		component: PasswordField,
		render: template,
		args: {
			invalid: false,
			disabled: false,
			readonly: false,
			placeholder: 'Minimal 12 karakter',
			labels: { show: 'Tampilkan password', hide: 'Sembunyikan password' }
		},
		argTypes: {
			invalid: { control: 'boolean' },
			disabled: { control: 'boolean' },
			readonly: { control: 'boolean' },
			placeholder: { control: 'text' },
			labels: { control: 'object' }
		}
	});
</script>

{#snippet template(args: PasswordFieldProps)}
	<PasswordField aria-label="Password" class="w-72" {...args} />
{/snippet}

<Story name="Playground" />
<Story name="Invalid" args={{ invalid: true }} />
<Story name="Disabled" args={{ disabled: true }} />
<Story name="Gelap" globals={{ theme: 'Gelap' }} />
