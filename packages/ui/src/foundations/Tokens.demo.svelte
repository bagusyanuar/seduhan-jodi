<script lang="ts">
	/** Showcase of every token of docs/architecture/web-foundation.md sections 5.3 and 5.4. */
	const tones = ['danger', 'success', 'warning', 'info'];

	const colorGroups: { title: string; roles: string[] }[] = [
		{
			title: 'Surface',
			roles: [
				'canvas',
				'surface',
				'surface-subtle',
				'surface-muted',
				'surface-raised',
				'surface-overlay'
			]
		},
		{ title: 'Ink', roles: ['ink', 'ink-muted', 'ink-subtle', 'ink-disabled', 'ink-inverse'] },
		{ title: 'Line', roles: ['line', 'line-subtle', 'line-strong'] },
		{
			title: 'Brand',
			roles: ['brand-solid', 'brand-solid-hover', 'brand-fg', 'brand-surface', 'brand-line']
		},
		{ title: 'Accent', roles: ['accent-solid', 'accent-fg', 'accent-surface', 'accent-line'] },
		{
			title: 'Status',
			roles: tones.flatMap((tone) =>
				['solid', 'fg', 'surface', 'line', 'text'].map((p) => `${tone}-${p}`)
			)
		},
		{ title: 'Lainnya', roles: ['sidebar', 'sidebar-active', 'overlay', 'focus-ring'] },
		{ title: 'Chart', roles: ['chart-1', 'chart-2', 'chart-3', 'chart-4', 'chart-5', 'chart-6'] }
	];

	const spacing: { name: string; use: string }[] = [
		{ name: 'tight', use: 'Jarak ikon ke label di dalam kontrol' },
		{ name: 'cozy', use: 'Jarak bawaan antar elemen' },
		{ name: 'loose', use: 'Tumpukan field form, baris list' },
		{ name: 'control-x', use: 'Padding horizontal tombol dan input' },
		{ name: 'control-y', use: 'Padding vertikal tombol dan input' },
		{ name: 'compact', use: 'Baris padat, item menu, popover' },
		{ name: 'surface', use: 'Padding card dan dialog' }
	];

	const typeScale: { className: string; label: string }[] = [
		{ className: 'text-2xl font-semibold tracking-tight', label: 'text-2xl semibold' },
		{ className: 'text-xl font-semibold tracking-tight', label: 'text-xl semibold' },
		{ className: 'text-lg font-semibold', label: 'text-lg semibold' },
		{ className: 'text-base font-medium', label: 'text-base medium' },
		{ className: 'text-sm', label: 'text-sm (batas bawah teks UI)' },
		{ className: 'text-sm text-ink-muted', label: 'text-sm ink-muted' }
	];
</script>

<main class="gap-loose bg-canvas p-surface text-ink flex flex-col">
	<h1 class="text-2xl font-semibold tracking-tight">Design token</h1>

	{#each colorGroups as group (group.title)}
		<section class="gap-cozy flex flex-col" aria-labelledby="group-{group.title}">
			<h2 id="group-{group.title}" class="text-lg font-semibold">{group.title}</h2>
			<ul class="gap-cozy grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6">
				{#each group.roles as role (role)}
					<li class="gap-tight border-line bg-surface p-compact flex flex-col rounded-lg border">
						<span
							class="border-line-subtle h-10 rounded-md border"
							style:background-color="var(--color-{role})"
						></span>
						<code class="text-sm">{role}</code>
					</li>
				{/each}
			</ul>
		</section>
	{/each}

	<section class="gap-cozy flex flex-col" aria-labelledby="group-density">
		<h2 id="group-density" class="text-lg font-semibold">Density</h2>
		<ul class="gap-cozy flex flex-col">
			{#each spacing as item (item.name)}
				<li class="gap-loose flex items-center">
					<span class="bg-brand-solid h-4" style:width="var(--spacing-{item.name})"></span>
					<code class="w-28 text-sm">{item.name}</code>
					<span class="text-ink-muted text-sm">{item.use}</span>
				</li>
			{/each}
		</ul>
	</section>

	<section class="gap-cozy flex flex-col" aria-labelledby="group-radius">
		<h2 id="group-radius" class="text-lg font-semibold">Radius</h2>
		<div class="gap-loose flex">
			<div
				class="border-line bg-surface flex size-24 items-center justify-center rounded-md border"
			>
				<code class="text-sm">rounded-md</code>
			</div>
			<div
				class="border-line bg-surface flex size-24 items-center justify-center rounded-lg border"
			>
				<code class="text-sm">rounded-lg</code>
			</div>
			<div
				class="border-line bg-surface flex size-24 items-center justify-center rounded-full border"
			>
				<code class="text-sm">full</code>
			</div>
		</div>
	</section>

	<section class="gap-cozy flex flex-col" aria-labelledby="group-type">
		<h2 id="group-type" class="text-lg font-semibold">Tipografi</h2>
		<ul class="gap-cozy flex flex-col">
			{#each typeScale as item (item.label)}
				<li class={item.className}>{item.label}</li>
			{/each}
		</ul>
	</section>
</main>
