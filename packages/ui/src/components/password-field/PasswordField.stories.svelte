<script module lang="ts">
	import { defineMeta } from '@storybook/sveltekit';
	import PasswordField, { type PasswordFieldProps } from './PasswordField.svelte';

	const { Story } = defineMeta({
		title: 'Komponen/PasswordField',
		component: PasswordField,
		render: template,
		args: { invalid: false, disabled: false },
		argTypes: { invalid: { control: 'boolean' }, disabled: { control: 'boolean' } }
	});
</script>

{#snippet template(args: PasswordFieldProps)}
	<PasswordField aria-label="Password" class="w-72" {...args} />
{/snippet}

<Story name="Playground" />
<Story name="Invalid" args={{ invalid: true }} />
<Story name="Disabled" args={{ disabled: true }} />
<Story name="Gelap" globals={{ theme: 'Gelap' }} />
