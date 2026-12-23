import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { createMemoryHistory, createRouter, RouterProvider } from '@tanstack/react-router';
import { cleanup, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createApiClient } from '@/lib/api/client';
import { routeTree } from '@/routeTree.gen';
import { authKeys } from './queries';

const activeStaff = {
	id: '11111111-1111-1111-1111-111111111111',
	email: 'curator@museum.org',
	displayName: 'Ada Lovelace',
	roles: ['curator', 'editor']
};

function jsonResponse(body: unknown, status = 200) {
	return new Response(JSON.stringify(body), {
		status,
		headers: {
			'Content-Type': status >= 400 ? 'application/problem+json' : 'application/json'
		}
	});
}

function createUnauthenticatedFetchMock() {
	return vi.fn<typeof globalThis.fetch>().mockImplementation(async (input) => {
		const req = input as Request;
		if (req.url === 'http://localhost/api/v1/auth/me') {
			return jsonResponse(
				{
					type: 'https://museum-portal.local/problems/unauthorized',
					title: 'Unauthorized',
					status: 401,
					detail: 'Authentication required.'
				},
				401
			);
		}
		return new Response(null, { status: 404 });
	});
}

function renderApp(initialEntry: string, fetchMock: typeof globalThis.fetch) {
	const queryClient = new QueryClient({
		defaultOptions: {
			queries: { retry: false },
			mutations: { retry: false }
		}
	});
	const apiClient = createApiClient({ baseUrl: 'http://localhost', fetch: fetchMock });

	const router = createRouter({
		routeTree,
		context: { queryClient, apiClient },
		history: createMemoryHistory({ initialEntries: [initialEntry] })
	});

	render(
		<QueryClientProvider client={queryClient}>
			<RouterProvider router={router} />
		</QueryClientProvider>
	);

	return { router, queryClient };
}

describe('Auth session guard and sign-out', () => {
	afterEach(() => {
		cleanup();
	});

	it('redirects unauthenticated /admin access to /login?redirect=... without flashing protected UI', async () => {
		const fetchMock = createUnauthenticatedFetchMock();

		const { router } = renderApp('/admin?tab=overview', fetchMock);

		expect(await screen.findByRole('heading', { name: 'Museum Portal' })).toBeInTheDocument();
		expect(screen.queryByText('Ada Lovelace')).not.toBeInTheDocument();
		expect(screen.queryByRole('button', { name: 'Sign out' })).not.toBeInTheDocument();
		expect(router.state.location.pathname).toBe('/login');
		expect(router.state.location.search).toEqual({ redirect: '/admin?tab=overview' });
	});

	it('redirects already-authenticated /login access to /admin when ?redirect= is unsafe', async () => {
		const fetchMock = vi.fn<typeof globalThis.fetch>().mockImplementation(async (input) => {
			const req = input as Request;
			if (req.url === 'http://localhost/api/v1/auth/me') {
				return jsonResponse(activeStaff, 200);
			}
			return new Response(null, { status: 404 });
		});

		const { router } = renderApp('/login?redirect=https%3A%2F%2Fevil.com', fetchMock);

		expect(await screen.findByText('Ada Lovelace')).toBeInTheDocument();
		expect(router.state.location.pathname).toBe('/admin');
	});

	it('redirects already-authenticated /login access to safe non-/admin ?redirect=', async () => {
		const fetchMock = vi.fn<typeof globalThis.fetch>().mockImplementation(async (input) => {
			const req = input as Request;
			if (req.url === 'http://localhost/api/v1/auth/me') {
				return jsonResponse(activeStaff, 200);
			}
			if (req.url === 'http://localhost/api/v1/health') {
				return jsonResponse({ status: 'ok', database: 'up' }, 200);
			}
			return new Response(null, { status: 404 });
		});

		const { router } = renderApp('/login?redirect=%2F%3Ffrom%3Dlogin', fetchMock);

		await waitFor(() => {
			expect(router.state.location.pathname).toBe('/');
			expect(router.state.location.searchStr).toBe('?from=login');
		});
	});

	it('navigates to safe ?redirect= on login and falls back to /admin for external URLs without extra /auth/me fetch', async () => {
		const user = userEvent.setup();
		let authenticated = false;
		let meCalls = 0;
		const fetchMock = vi.fn<typeof globalThis.fetch>().mockImplementation(async (input) => {
			const req = input as Request;
			if (req.url === 'http://localhost/api/v1/auth/me') {
				meCalls += 1;
				return authenticated ? jsonResponse(activeStaff, 200) : jsonResponse({ status: 401 }, 401);
			}
			if (req.url === 'http://localhost/api/v1/auth/login' && req.method === 'POST') {
				authenticated = true;
				return jsonResponse(activeStaff, 200);
			}
			return new Response(null, { status: 404 });
		});

		const { router } = renderApp('/login?redirect=https%3A%2F%2Fevil.com', fetchMock);

		await user.type(await screen.findByLabelText('Email'), 'curator@museum.org');
		await user.type(screen.getByLabelText('Password'), 'SecretPass123!');
		await user.click(screen.getByRole('button', { name: 'Sign in' }));

		expect(await screen.findByText('Ada Lovelace')).toBeInTheDocument();
		expect(router.state.location.pathname).toBe('/admin');
		expect(meCalls).toBe(1);
	});

	it('navigates to safe non-/admin ?redirect= on login', async () => {
		const user = userEvent.setup();
		let authenticated = false;
		const fetchMock = vi.fn<typeof globalThis.fetch>().mockImplementation(async (input) => {
			const req = input as Request;
			if (req.url === 'http://localhost/api/v1/auth/me') {
				return authenticated ? jsonResponse(activeStaff, 200) : jsonResponse({ status: 401 }, 401);
			}
			if (req.url === 'http://localhost/api/v1/auth/login' && req.method === 'POST') {
				authenticated = true;
				return jsonResponse(activeStaff, 200);
			}
			if (req.url === 'http://localhost/api/v1/health') {
				return jsonResponse({ status: 'ok', database: 'up' }, 200);
			}
			return new Response(null, { status: 404 });
		});

		const { router } = renderApp('/login?redirect=%2F%3Ffrom%3Dlogin', fetchMock);

		await user.type(await screen.findByLabelText('Email'), 'curator@museum.org');
		await user.type(screen.getByLabelText('Password'), 'SecretPass123!');
		await user.click(screen.getByRole('button', { name: 'Sign in' }));

		await waitFor(() => {
			expect(router.state.location.pathname).toBe('/');
			expect(router.state.location.searchStr).toBe('?from=login');
		});
	});

	it('displays Staff Member details and Roles on /admin and signs out to /login', async () => {
		const user = userEvent.setup();
		let authenticated = true;
		const fetchMock = vi.fn<typeof globalThis.fetch>().mockImplementation(async (input) => {
			const req = input as Request;
			if (req.url === 'http://localhost/api/v1/auth/me') {
				return authenticated ? jsonResponse(activeStaff, 200) : jsonResponse({ status: 401 }, 401);
			}
			if (req.url === 'http://localhost/api/v1/auth/logout' && req.method === 'POST') {
				authenticated = false;
				return new Response(null, { status: 204 });
			}
			return new Response(null, { status: 404 });
		});

		const { router, queryClient } = renderApp('/admin', fetchMock);

		expect(await screen.findByText('Ada Lovelace')).toBeInTheDocument();
		expect(screen.getByText('curator@museum.org')).toBeInTheDocument();
		expect(screen.getByText('curator')).toBeInTheDocument();
		expect(screen.getByText('editor')).toBeInTheDocument();

		await user.click(screen.getByRole('button', { name: 'Sign out' }));

		expect(await screen.findByRole('heading', { name: 'Museum Portal' })).toBeInTheDocument();
		await waitFor(() => {
			expect(router.state.location.pathname).toBe('/login');
		});
		expect(queryClient.getQueryData(authKeys.me())).toBeNull();
		expect(
			fetchMock.mock.calls.some(
				([input]) =>
					(input as Request).url === 'http://localhost/api/v1/auth/logout' &&
					(input as Request).method === 'POST'
			)
		).toBe(true);
	});
});

describe('Forgot password navigation', () => {
	afterEach(() => {
		cleanup();
	});

	it('navigates from /login to /forgot-password and back to /login', async () => {
		const user = userEvent.setup();
		const fetchMock = createUnauthenticatedFetchMock();

		const { router } = renderApp('/login', fetchMock);

		const forgotLink = await screen.findByRole('link', { name: 'Forgot password?' });
		await user.click(forgotLink);

		await waitFor(() => {
			expect(router.state.location.pathname).toBe('/forgot-password');
		});
		expect(await screen.findByRole('heading', { name: 'Forgot password?' })).toBeInTheDocument();
		expect(screen.getByText(/contact a museum administrator/i)).toBeInTheDocument();

		const backLink = screen.getByRole('link', { name: /back to sign in/i });
		await user.click(backLink);

		await waitFor(() => {
			expect(router.state.location.pathname).toBe('/login');
		});
		expect(await screen.findByRole('heading', { name: 'Museum Portal' })).toBeInTheDocument();
	});
});
