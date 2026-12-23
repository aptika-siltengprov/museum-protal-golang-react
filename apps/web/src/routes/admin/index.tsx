import { createFileRoute } from '@tanstack/react-router';

export const Route = createFileRoute('/admin/')({
	ssr: false,
	component: AdminIndexPage
});

function AdminIndexPage() {
	return (
		<main className="mx-auto flex min-h-screen max-w-4xl flex-col gap-2 px-6 py-12">
			<h1 className="text-xl font-semibold tracking-tight">Museum Portal Admin</h1>
			<p className="text-muted-foreground text-xs">Internal management workspace.</p>
		</main>
	);
}
