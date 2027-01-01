<script module lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';

	export type AppShellProps = Omit<HTMLAttributes<HTMLDivElement>, 'children'> & {
		sidebar: Snippet;
		header: Snippet;
		children?: Snippet;
		labels?: { skipToContent: string; closeSidebar: string };
	};
</script>

<script lang="ts">
	import { Dialog as DialogPrimitive } from 'bits-ui';
	import IconX from '~icons/lucide/x';
	import { cn } from '../../utils/cn';
	import { FOCUS_RING } from '../../utils/interactive';
	import { setAppShellContext } from './app-shell.context';

	let {
		sidebar,
		header,
		children,
		labels = { skipToContent: 'Lewati ke konten', closeSidebar: 'Tutup menu' },
		class: className,
		...rest
	}: AppShellProps = $props();

	let sheetOpen = $state(false);
	const mainId = $props.id();

	setAppShellContext({ openSidebar: () => (sheetOpen = true) });

	/** Following a link in the sheet leaves the page it was opened on, so close it. */
	function closeOnNavigate(event: MouseEvent): void {
		if (event.target instanceof Element && event.target.closest('a[href]') !== null) {
			sheetOpen = false;
		}
	}
</script>

<div
	class={cn('bg-canvas text-ink min-h-dvh lg:grid lg:grid-cols-[16rem_minmax(0,1fr)]', className)}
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
		{labels.skipToContent}
	</a>
	<!-- eslint-enable svelte/no-navigation-without-resolve -->

	<aside class="bg-sidebar border-line hidden border-r lg:block">
		<div class="sticky top-0 h-dvh">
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
				<DialogPrimitive.Title class="sr-only">{labels.closeSidebar}</DialogPrimitive.Title>
				{@render sidebar()}
				<DialogPrimitive.Close
					class={cn(
						'text-ink hover:bg-surface-muted absolute top-3 right-3 flex size-9 items-center justify-center rounded-md',
						FOCUS_RING
					)}
					aria-label={labels.closeSidebar}
				>
					<IconX class="size-4" aria-hidden="true" />
				</DialogPrimitive.Close>
			</DialogPrimitive.Content>
		</DialogPrimitive.Portal>
	</DialogPrimitive.Root>

	<div class="flex min-w-0 flex-col">
		{@render header()}
		<main id={mainId} tabindex="-1" class="flex-1 p-6 outline-none lg:p-8">
			{@render children?.()}
		</main>
	</div>
</div>
