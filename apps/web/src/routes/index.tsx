import { RiBankLine, RiCheckboxCircleFill, RiErrorWarningFill } from '@remixicon/react';
import { useQuery } from '@tanstack/react-query';
import { createFileRoute } from '@tanstack/react-router';
import { format } from 'date-fns';
import { healthQueryOptions } from '@/lib/api/client';

export const Route = createFileRoute('/')({
	loader: async ({ context }) => {
		try {
			await context.queryClient.ensureQueryData(healthQueryOptions());
		} catch {
			// Render the unavailable state gracefully during SSR when the API is down.
		}
	},
	component: HomePage
});

export function HomePage() {
	const { data: health, error } = useQuery(healthQueryOptions());
	const formattedTimestamp = health?.timestamp ? format(new Date(health.timestamp), 'PPpp') : null;
	const errorMessage = error instanceof Error ? error.message : null;

	return (
		<main className="mx-auto flex min-h-screen max-w-3xl flex-col justify-center px-6 py-16">
			<div className="rounded-2xl border border-stone-200 bg-white p-8 shadow-sm">
				<div className="flex items-center gap-3 text-stone-900">
					<RiBankLine className="size-7 shrink-0" />
					<h1 className="text-2xl font-semibold tracking-tight">Museum Portal</h1>
					<span className="rounded-full bg-stone-100 px-2.5 py-0.5 text-xs font-medium text-stone-600">
						Beta Foundation
					</span>
				</div>

				<p className="mt-3 text-sm text-stone-600">
					Monorepo scaffold running TanStack Start (React 19 + SSR), Go (Chi + OpenAPI), and
					PostgreSQL.
				</p>

				<div className="mt-6 rounded-xl border border-stone-200 bg-stone-50 p-4">
					<div className="flex items-center justify-between gap-4">
						<span className="text-sm font-medium text-stone-700">
							API Health (`/api/v1/health`)
						</span>
						{health ? (
							<span className="inline-flex items-center gap-1.5 text-sm font-medium text-emerald-700">
								<RiCheckboxCircleFill className="size-[18px] shrink-0" />
								Connected (DB: {health.database})
							</span>
						) : (
							<span className="inline-flex items-center gap-1.5 text-sm font-medium text-amber-700">
								<RiErrorWarningFill className="size-[18px] shrink-0" />
								Unavailable
							</span>
						)}
					</div>

					{health ? (
						<dl className="mt-3 grid grid-cols-2 gap-3 border-t border-stone-200 pt-3 text-xs text-stone-600">
							<div>
								<dt className="font-medium text-stone-500">Version</dt>
								<dd className="mt-0.5 font-mono text-stone-800">{health.version ?? '—'}</dd>
							</div>
							<div>
								<dt className="font-medium text-stone-500">Checked At</dt>
								<dd className="mt-0.5 text-stone-800">{formattedTimestamp ?? '—'}</dd>
							</div>
						</dl>
					) : errorMessage ? (
						<p className="mt-2 text-xs text-amber-800">{errorMessage}</p>
					) : null}
				</div>

				<div className="mt-6 flex flex-wrap gap-3 text-sm">
					<a
						href="/api/docs"
						className="inline-flex items-center rounded-lg bg-stone-900 px-4 py-2 font-medium text-white transition hover:bg-stone-700"
					>
						OpenAPI Docs (Scalar)
					</a>
					<a
						href="/api/openapi.yaml"
						className="inline-flex items-center rounded-lg border border-stone-300 px-4 py-2 font-medium text-stone-700 transition hover:bg-stone-100"
					>
						openapi.yaml
					</a>
				</div>
			</div>
		</main>
	);
}
