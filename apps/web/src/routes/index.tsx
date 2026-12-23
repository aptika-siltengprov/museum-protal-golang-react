import { RiBankLine, RiCheckboxCircleFill, RiErrorWarningFill } from '@remixicon/react';
import { useQuery } from '@tanstack/react-query';
import { createFileRoute } from '@tanstack/react-router';
import { format } from 'date-fns';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
	Card,
	CardAction,
	CardContent,
	CardDescription,
	CardFooter,
	CardHeader,
	CardTitle
} from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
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
		<main className="mx-auto flex min-h-screen max-w-2xl flex-col justify-center px-6 py-16">
			<Card>
				<CardHeader>
					<div className="flex items-center gap-2">
						<RiBankLine className="text-foreground size-5 shrink-0" />
						<CardTitle className="text-lg">Museum Portal</CardTitle>
					</div>
					<CardDescription>
						Monorepo scaffold running TanStack Start (React 19 + SSR), Go (Chi + OpenAPI), and
						PostgreSQL.
					</CardDescription>
					<CardAction>
						<Badge variant="secondary">Beta Foundation</Badge>
					</CardAction>
				</CardHeader>

				<CardContent className="flex flex-col gap-4">
					<Alert variant={health ? 'default' : 'destructive'}>
						{health ? <RiCheckboxCircleFill /> : <RiErrorWarningFill />}
						<AlertTitle className="flex flex-wrap items-center justify-between gap-2">
							<span>API Health (/api/v1/health)</span>
							<Badge variant={health ? 'secondary' : 'destructive'}>
								{health ? `Connected (DB: ${health.database})` : 'Unavailable'}
							</Badge>
						</AlertTitle>
						{health ? (
							<AlertDescription>
								<Separator className="my-2" />
								<dl className="grid grid-cols-2 gap-3 text-xs">
									<div className="flex flex-col gap-0.5">
										<dt className="text-muted-foreground">Version</dt>
										<dd className="text-foreground font-mono">{health.version ?? '—'}</dd>
									</div>
									<div className="flex flex-col gap-0.5">
										<dt className="text-muted-foreground">Checked At</dt>
										<dd className="text-foreground">{formattedTimestamp ?? '—'}</dd>
									</div>
								</dl>
							</AlertDescription>
						) : errorMessage ? (
							<AlertDescription>{errorMessage}</AlertDescription>
						) : null}
					</Alert>
				</CardContent>

				<CardFooter className="flex flex-wrap gap-2">
					<Button render={<a href="/api/docs" />} nativeButton={false}>
						OpenAPI Docs (Scalar)
					</Button>
					<Button variant="outline" render={<a href="/api/openapi.yaml" />} nativeButton={false}>
						openapi.yaml
					</Button>
				</CardFooter>
			</Card>
		</main>
	);
}
