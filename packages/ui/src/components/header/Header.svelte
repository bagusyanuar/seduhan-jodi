<script module lang="ts">
	export type { Breadcrumb, HeaderLabels, HeaderProps } from './header.types';
</script>

<script lang="ts">
	import IconChevronDown from '~icons/lucide/chevron-down';
	import IconKeyRound from '~icons/lucide/key-round';
	import IconLogOut from '~icons/lucide/log-out';
	import IconMenu from '~icons/lucide/menu';
	import IconPanelLeft from '~icons/lucide/panel-left';
	import IconUser from '~icons/lucide/user';
	import { cn } from '../../utils/cn';
	import { getAppShellContext } from '../app-shell';
	import { Button } from '../button';
	import { DropdownMenu, type DropdownMenuItem } from '../dropdown-menu';
	import { ThemeToggle } from '../theme-toggle';
	import { Typography } from '../typography';
	import type { HeaderLabels, HeaderProps } from './header.types';

	const DEFAULT_LABELS: HeaderLabels = {
		breadcrumbs: 'Jejak halaman',
		openSidebar: 'Buka menu',
		collapseSidebar: 'Ciutkan sidebar',
		expandSidebar: 'Lebarkan sidebar',
		account: 'Menu akun',
		openProfile: 'Akun saya',
		changePassword: 'Ganti password',
		logout: 'Keluar'
	};

	let {
		title,
		breadcrumbs,
		actions,
		user,
		onLogout,
		onOpenProfile,
		onChangePassword,
		labels,
		class: className,
		...rest
	}: HeaderProps = $props();

	const shell = getAppShellContext();
	const text = $derived({ ...DEFAULT_LABELS, ...labels });
	const initial = $derived(user.name.trim().charAt(0).toUpperCase());

	const items: DropdownMenuItem[] = $derived([
		...(onOpenProfile
			? [{ label: text.openProfile, icon: openProfileIcon, onSelect: onOpenProfile }]
			: []),
		...(onChangePassword
			? [{ label: text.changePassword, icon: changePasswordIcon, onSelect: onChangePassword }]
			: []),
		{ label: text.logout, icon: logoutIcon, tone: 'danger' as const, onSelect: onLogout }
	]);
</script>

{#snippet openProfileIcon()}<IconUser class="size-4" />{/snippet}
{#snippet changePasswordIcon()}<IconKeyRound class="size-4" />{/snippet}
{#snippet logoutIcon()}<IconLogOut class="size-4" />{/snippet}

{#snippet accountHeader()}
	<p class="text-ink truncate text-sm font-medium">{user.name}</p>
	<p class="text-ink-muted truncate text-sm">{user.companyName}</p>
{/snippet}

<header
	class={cn(
		'bg-canvas border-line gap-cozy sticky top-0 z-30 flex min-h-16 items-center border-b px-6 py-2 lg:px-8',
		className
	)}
	{...rest}
>
	{#if shell}
		<Button
			variant="ghost"
			size="icon"
			class="lg:hidden"
			aria-label={text.openSidebar}
			onclick={() => shell.openSidebar()}
		>
			<IconMenu class="size-4" aria-hidden="true" />
		</Button>
		<Button
			variant="ghost"
			size="icon"
			class="hidden lg:inline-flex"
			aria-label={shell.collapsed ? text.expandSidebar : text.collapseSidebar}
			aria-expanded={!shell.collapsed}
			onclick={() => shell.toggleSidebar()}
		>
			<IconPanelLeft class="size-4" aria-hidden="true" />
		</Button>
	{/if}

	<div class="min-w-0 flex-1">
		{#if breadcrumbs && breadcrumbs.length > 0}
			<nav aria-label={text.breadcrumbs}>
				<ol class="text-ink-muted flex flex-wrap items-center gap-1 text-sm">
					{#each breadcrumbs as crumb, index (index)}
						<li class="flex items-center gap-1">
							{#if index > 0}<span aria-hidden="true">/</span>{/if}
							{#if crumb.href}
								<!-- eslint-disable svelte/no-navigation-without-resolve -->
								<a href={crumb.href} class="hover:text-ink underline-offset-2 hover:underline">
									{crumb.label}
								</a>
								<!-- eslint-enable svelte/no-navigation-without-resolve -->
							{:else}
								<span>{crumb.label}</span>
							{/if}
						</li>
					{/each}
				</ol>
			</nav>
		{/if}
		<Typography as="h1" variant="subheading" class="truncate">{title}</Typography>
	</div>

	<div class="gap-cozy flex shrink-0 items-center">
		{@render actions?.()}
		<ThemeToggle />
		<DropdownMenu {items} header={accountHeader}>
			{#snippet trigger({ props })}
				<Button {...props} variant="ghost" aria-label="{text.account}: {user.name}">
					<span
						class="bg-brand-surface text-ink flex size-7 items-center justify-center rounded-full text-sm font-medium"
						aria-hidden="true"
					>
						{initial}
					</span>
					<IconChevronDown class="size-4" aria-hidden="true" />
				</Button>
			{/snippet}
		</DropdownMenu>
	</div>
</header>
