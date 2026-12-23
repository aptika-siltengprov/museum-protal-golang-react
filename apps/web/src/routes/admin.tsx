import { createFileRoute, Outlet, redirect } from '@tanstack/react-router';
import { meQueryOptions } from '@/features/auth';

export const Route = createFileRoute('/admin')({
	ssr: false,
	beforeLoad: async ({ context, location }) => {
		const staffMember = await context.queryClient.fetchQuery(meQueryOptions(context.apiClient));
		if (!staffMember) {
			const hash = location.hash
				? location.hash.startsWith('#')
					? location.hash
					: `#${location.hash}`
				: '';
			throw redirect({
				to: '/login',
				search: { redirect: `${location.pathname}${location.searchStr}${hash}` }
			});
		}
		return { staffMember };
	},
	component: AdminLayout
});

function AdminLayout() {
	return <Outlet />;
}
