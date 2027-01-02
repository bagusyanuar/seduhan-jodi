<script module lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';

	export type AppShellLabels = {
		skipToContent: string;
		closeSidebar: string;
		sidebarTitle: string;
	};

	export type AppShellProps = Omit<HTMLAttributes<HTMLDivElement>, 'children'> & {
		sidebar: Snippet;
		header: Snippet;
		/** Changing this value scrolls the desktop inset panel back to the top. */
		scrollKey?: string;
		children?: Snippet;
		labels?: Partial<AppShellLabels>;
	};
</script>

<script lang="ts">
	import { Dialog as DialogPrimitive } from 'bits-ui';
	import IconX from '~icons/lucide/x';
	import { cn } from '../../utils/cn';
	import { FOCUS_RING } from '../../utils/interactive';
	import { setAppShellContext } from './app-shell.context';

	const DEFAULT_LABELS: AppShellLabels = {
		skipToContent: 'Lewati ke konten',
		closeSidebar: 'Tutup menu',
		sidebarTitle: 'Menu'
	};

	let {
		sidebar,
		header,
		scrollKey,
		children,
		labels,
		class: className,
		...rest
	}: AppShellProps = $props();

	const text = $derived({ ...DEFAULT_LABELS, ...labels });
	let sheetOpen = $state(false);
	let panelRef = $state<HTMLDivElement | null>(null);
	let mainRef = $state<HTMLElement | null>(null);
	const mainId = $props.id();

	setAppShellContext({ openSidebar: () => (sheetOpen = true) });

	let hasMounted = false;
	$effect(() => {
		void scrollKey;
		if (panelRef) panelRef.scrollTop = 0;
		if (hasMounted) {
			mainRef?.focus({ preventScroll: true });
		}
		hasMounted = true;
	});

	// The sheet is hidden with `lg:hidden`, so close it when the viewport reaches `lg` (64rem /
	// 1024px) to clear bits-ui's body scroll lock and pointer-events block.
	$effect(() => {
		const mediaQuery = window.matchMedia('(min-width: 64rem)');
		const sync = () => {
			if (mediaQuery.matches) sheetOpen = false;
		};
		sync();
		mediaQuery.addEventListener('change', sync);
		return () => mediaQuery.removeEventListener('change', sync);
	});

	/** Following a link in the sheet leaves the page it was opened on, so close it. */
	function closeOnNavigate(event: MouseEvent): void {
		if (event.target instanceof Element && event.target.closest('a[href]') !== null) {
			sheetOpen = false;
		}
	}
</script>

<div
	class={cn(
		'bg-canvas text-ink lg:bg-sidebar min-h-dvh lg:grid lg:h-dvh lg:grid-cols-[16rem_minmax(0,1fr)] lg:grid-rows-1 lg:overflow-hidden',
		className
	)}
	{...rest}
>
	<!-- In-page anchor, not a route: it moves focus to <main>. -->
	<!-- eslint-disable svelte/no-navigation-without-resolve -->
	<a
		href="#{mainId}"
		class={cn(
			'bg-surface text-ink border-line fixed top-2 left-2 z-50 -translate-y-16 rounded-md border px-3 py-2 text-sm font-medium focus:translate-y-0',
			FOCUS_RING
		)}
	>
		{text.skipToContent}
	</a>
	<!-- eslint-enable svelte/no-navigation-without-resolve -->

	<aside class="hidden lg:block lg:min-h-0">
		<div class="h-full">
			{@render sidebar()}
		</div>
	</aside>

	<DialogPrimitive.Root bind:open={sheetOpen}>
		<DialogPrimitive.Portal>
			<DialogPrimitive.Overlay class="bg-overlay fixed inset-0 z-40 lg:hidden" />
			<DialogPrimitive.Content
				class="bg-sidebar border-line fixed inset-y-0 left-0 z-50 w-72 max-w-[85vw] border-r outline-none lg:hidden"
				onclick={closeOnNavigate}
				aria-describedby={undefined}
			>
				<DialogPrimitive.Title class="sr-only">{text.sidebarTitle}</DialogPrimitive.Title>
				{@render sidebar()}
				<DialogPrimitive.Close
					class={cn(
						'text-ink hover:bg-surface-muted absolute top-3 right-3 flex size-9 items-center justify-center rounded-md',
						FOCUS_RING
					)}
					aria-label={text.closeSidebar}
				>
					<IconX class="size-4" aria-hidden="true" />
				</DialogPrimitive.Close>
			</DialogPrimitive.Content>
		</DialogPrimitive.Portal>
	</DialogPrimitive.Root>

	<div class="flex min-w-0 flex-col lg:min-h-0 lg:py-2 lg:pr-2">
		<div
			bind:this={panelRef}
			class="lg:bg-canvas lg:border-line flex min-w-0 flex-1 flex-col lg:min-h-0 lg:overflow-y-auto lg:rounded-lg lg:border"
		>
			{@render header()}
			<main bind:this={mainRef} id={mainId} tabindex="-1" class="flex-1 p-6 outline-none lg:p-8">
				{@render children?.()}
			</main>
		</div>
	</div>
</div>
