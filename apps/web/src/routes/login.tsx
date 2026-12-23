import { createFileRoute, redirect, useNavigate } from '@tanstack/react-router';
import { z } from 'zod';
import { LoginForm, meQueryOptions, resolveSafeRedirect } from '@/features/auth';

const loginSearchSchema = z.object({
	redirect: z.string().optional()
});

export const Route = createFileRoute('/login')({
	ssr: false,
	validateSearch: loginSearchSchema,
	beforeLoad: async ({ context, search }) => {
		const staffMember = await context.queryClient.fetchQuery(meQueryOptions(context.apiClient));
		if (staffMember) {
			throw redirect({ href: resolveSafeRedirect(search.redirect) });
		}
	},
	component: LoginPage
});

function LoginPage() {
	const { apiClient } = Route.useRouteContext();
	const { redirect: rawRedirect } = Route.useSearch();
	const navigate = useNavigate();

	return (
		<main className="flex min-h-screen flex-col items-center justify-center px-6 py-12">
			<LoginForm
				client={apiClient}
				onSuccess={() => {
					void navigate({ href: resolveSafeRedirect(rawRedirect) });
				}}
			/>
		</main>
	);
}
