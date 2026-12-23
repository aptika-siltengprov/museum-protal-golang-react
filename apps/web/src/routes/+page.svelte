<script lang="ts">
	import { format } from 'date-fns';
	import Bank from 'phosphor-svelte/lib/Bank';
	import CheckCircle from 'phosphor-svelte/lib/CheckCircle';
	import WarningCircle from 'phosphor-svelte/lib/WarningCircle';
	import type { PageData } from './$types';

	let { data }: { data: PageData } = $props();

	const formattedTimestamp = $derived(
		data.health?.timestamp ? format(new Date(data.health.timestamp), 'PPpp') : null
	);
</script>

<main class="mx-auto flex min-h-screen max-w-3xl flex-col justify-center px-6 py-16">
	<div class="rounded-2xl border border-stone-200 bg-white p-8 shadow-sm">
		<div class="flex items-center gap-3 text-stone-900">
			<Bank size={28} weight="duotone" />
			<h1 class="text-2xl font-semibold tracking-tight">Museum Portal</h1>
			<span class="rounded-full bg-stone-100 px-2.5 py-0.5 text-xs font-medium text-stone-600">
				Beta Foundation
			</span>
		</div>

		<p class="mt-3 text-sm text-stone-600">
			Monorepo scaffold running SvelteKit 5, Go (Chi + OpenAPI), and PostgreSQL.
		</p>

		<div class="mt-6 rounded-xl border border-stone-200 bg-stone-50 p-4">
			<div class="flex items-center justify-between gap-4">
				<span class="text-sm font-medium text-stone-700">API Health (`/api/v1/health`)</span>
				{#if data.health}
					<span class="inline-flex items-center gap-1.5 text-sm font-medium text-emerald-700">
						<CheckCircle size={18} weight="fill" />
						Connected (DB: {data.health.database})
					</span>
				{:else}
					<span class="inline-flex items-center gap-1.5 text-sm font-medium text-amber-700">
						<WarningCircle size={18} weight="fill" />
						Unavailable
					</span>
				{/if}
			</div>

			{#if data.health}
				<dl
					class="mt-3 grid grid-cols-2 gap-3 border-t border-stone-200 pt-3 text-xs text-stone-600"
				>
					<div>
						<dt class="font-medium text-stone-500">Version</dt>
						<dd class="mt-0.5 font-mono text-stone-800">{data.health.version ?? '—'}</dd>
					</div>
					<div>
						<dt class="font-medium text-stone-500">Checked At</dt>
						<dd class="mt-0.5 text-stone-800">{formattedTimestamp ?? '—'}</dd>
					</div>
				</dl>
			{:else if data.errorMessage}
				<p class="mt-2 text-xs text-amber-800">{data.errorMessage}</p>
			{/if}
		</div>

		<div class="mt-6 flex flex-wrap gap-3 text-sm">
			<!-- eslint-disable svelte/no-navigation-without-resolve -->
			<a
				href="/api/docs"
				rel="external"
				class="inline-flex items-center rounded-lg bg-stone-900 px-4 py-2 font-medium text-white transition hover:bg-stone-700"
			>
				OpenAPI Docs (Scalar)
			</a>
			<a
				href="/api/openapi.yaml"
				rel="external"
				class="inline-flex items-center rounded-lg border border-stone-300 px-4 py-2 font-medium text-stone-700 transition hover:bg-stone-100"
			>
				openapi.yaml
			</a>
			<!-- eslint-enable svelte/no-navigation-without-resolve -->
		</div>
	</div>
</main>
