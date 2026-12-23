import { createFileRoute, Outlet, redirect } from '@tanstack/react-router';
import { meQueryOptions } from '@/features/auth';

export const Route = createFileRoute('/admin')({
	ssr: false,
	beforeLoad: async ({ context, location }) => {
		const staffMember = await context.queryClient.ensureQueryData(
			meQueryOptions(context.apiClient)
		);
		if (!staffMember) {
			throw redirect({
				to: '/login',
				search: { redirect: `${location.pathname}${location.searchStr}` }
			});
		}
		return { staffMember };
	},
	component: AdminLayout
});

function AdminLayout() {
	return <Outlet />;
}
