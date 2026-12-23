import { createFileRoute, useNavigate } from '@tanstack/react-router';
import { AdminSessionCard } from '@/features/auth';

export const Route = createFileRoute('/admin/')({
	ssr: false,
	component: AdminIndexPage
});

function AdminIndexPage() {
	const { staffMember, apiClient } = Route.useRouteContext();
	const navigate = useNavigate();

	return (
		<main className="mx-auto flex min-h-screen max-w-4xl flex-col gap-6 px-6 py-12">
			<div className="flex flex-col gap-1">
				<h1 className="text-xl font-semibold tracking-tight">Museum Portal Admin</h1>
				<p className="text-muted-foreground text-xs">Internal management workspace.</p>
			</div>
			<AdminSessionCard
				staffMember={staffMember}
				client={apiClient}
				onSignedOut={() => void navigate({ to: '/login' })}
			/>
		</main>
	);
}
