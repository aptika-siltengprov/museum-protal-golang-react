import type { QueryClient } from '@tanstack/react-query';
import { createRootRouteWithContext, HeadContent, Outlet, Scripts } from '@tanstack/react-router';
import type { ReactNode } from 'react';
import type { apiClient as defaultApiClient } from '@/lib/api/client';
import appCss from '../app.css?url';

export interface RouterContext {
	queryClient: QueryClient;
	apiClient?: typeof defaultApiClient;
}

export const Route = createRootRouteWithContext<RouterContext>()({
	head: () => ({
		meta: [
			{ charSet: 'utf-8' },
			{ name: 'viewport', content: 'width=device-width, initial-scale=1' },
			{ title: 'Museum Portal' }
		],
		links: [{ rel: 'stylesheet', href: appCss }]
	}),
	component: RootComponent
});

function RootComponent() {
	return (
		<RootDocument>
			<Outlet />
		</RootDocument>
	);
}

function RootDocument({ children }: { children: ReactNode }) {
	return (
		<html lang="en">
			<head>
				<HeadContent />
			</head>
			<body className="bg-background text-foreground antialiased">
				{children}
				<Scripts />
			</body>
		</html>
	);
}
