import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import {
	createMemoryHistory,
	createRootRoute,
	createRoute,
	createRouter,
	Outlet,
	RouterProvider
} from '@tanstack/react-router';
import { cleanup, render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createApiClient } from '@/lib/api/client';
import { LoginForm } from './login-form';

function renderWithRouter(fetchMock: typeof globalThis.fetch) {
	const queryClient = new QueryClient({
		defaultOptions: {
			queries: { retry: false },
			mutations: { retry: false }
		}
	});
	const client = createApiClient({ baseUrl: 'http://localhost', fetch: fetchMock });

	const rootRoute = createRootRoute({ component: () => <Outlet /> });
	const loginRoute = createRoute({
		getParentRoute: () => rootRoute,
		path: '/login',
		component: function LoginTestPage() {
			const navigate = loginRoute.useNavigate();
			return <LoginForm client={client} onSuccess={() => void navigate({ to: '/admin' })} />;
		}
	});
	const adminRoute = createRoute({
		getParentRoute: () => rootRoute,
		path: '/admin',
		component: () => <div>Admin Workspace</div>
	});
	const router = createRouter({
		routeTree: rootRoute.addChildren([loginRoute, adminRoute]),
		history: createMemoryHistory({ initialEntries: ['/login'] })
	});

	render(
		<QueryClientProvider client={queryClient}>
			<RouterProvider router={router} />
		</QueryClientProvider>
	);

	return { router };
}

describe('LoginForm', () => {
	afterEach(() => {
		cleanup();
	});
	it('renders minimalist staff login layout without social, signup, or legal clutter', async () => {
		const fetchMock = vi.fn();
		renderWithRouter(fetchMock);

		expect(await screen.findByRole('heading', { name: 'Museum Portal' })).toBeInTheDocument();
		expect(screen.getByText('Sign in with your staff credentials')).toBeInTheDocument();
		expect(screen.getByLabelText('Email')).toHaveAttribute('autocomplete', 'email');
		expect(screen.getByLabelText('Password')).toHaveAttribute('autocomplete', 'current-password');
		expect(screen.getByRole('link', { name: 'Forgot password?' })).toHaveAttribute(
			'href',
			'/forgot-password'
		);
		expect(screen.getByRole('switch', { name: 'Stay logged in' })).toHaveAttribute(
			'aria-checked',
			'false'
		);
		expect(screen.getByRole('button', { name: 'Sign in' })).toBeInTheDocument();

		expect(screen.queryByText(/sign up/i)).not.toBeInTheDocument();
		expect(screen.queryByText(/google|apple/i)).not.toBeInTheDocument();
		expect(screen.queryByText(/terms|privacy/i)).not.toBeInTheDocument();
	});

	it('toggles password visibility and accessible button label', async () => {
		const user = userEvent.setup();
		renderWithRouter(vi.fn());

		const passwordInput = await screen.findByLabelText('Password');
		expect(passwordInput).toHaveAttribute('type', 'password');

		const toggle = screen.getByRole('button', { name: 'Show password' });
		await user.click(toggle);
		expect(passwordInput).toHaveAttribute('type', 'text');
		expect(screen.getByRole('button', { name: 'Hide password' })).toBeInTheDocument();

		await user.click(screen.getByRole('button', { name: 'Hide password' }));
		expect(passwordInput).toHaveAttribute('type', 'password');
		expect(screen.getByRole('button', { name: 'Show password' })).toBeInTheDocument();
	});

	it('validates fields client-side before sending a network request', async () => {
		const user = userEvent.setup();
		const fetchMock = vi.fn();
		renderWithRouter(fetchMock);

		await user.click(await screen.findByRole('button', { name: 'Sign in' }));
		expect(screen.getByText('Email is required.')).toBeInTheDocument();
		expect(screen.getByText('Password is required.')).toBeInTheDocument();
		expect(fetchMock).not.toHaveBeenCalled();

		await user.type(screen.getByLabelText('Email'), 'not-an-email');
		await user.type(screen.getByLabelText('Password'), 'secret');
		await user.click(screen.getByRole('button', { name: 'Sign in' }));
		expect(screen.getByText('Please enter a valid email address.')).toBeInTheDocument();
		expect(fetchMock).not.toHaveBeenCalled();
	});

	it('submits valid credentials and navigates to /admin on success', async () => {
		const user = userEvent.setup();
		const fetchMock = vi.fn<typeof globalThis.fetch>().mockResolvedValue(
			new Response(
				JSON.stringify({
					id: '11111111-1111-1111-1111-111111111111',
					email: 'curator@museum.org',
					displayName: 'Ada Lovelace',
					roles: ['curator']
				}),
				{ status: 200, headers: { 'Content-Type': 'application/json' } }
			)
		);
		const { router } = renderWithRouter(fetchMock);

		await user.type(await screen.findByLabelText('Email'), '  curator@museum.org  ');
		await user.type(screen.getByLabelText('Password'), 'SecretPass123!');
		await user.click(screen.getByRole('button', { name: 'Sign in' }));

		expect(await screen.findByText('Admin Workspace')).toBeInTheDocument();
		expect(router.state.location.pathname).toBe('/admin');
		expect(fetchMock).toHaveBeenCalledTimes(1);

		const calledReq = fetchMock.mock.calls[0]?.[0] as Request;
		expect(calledReq.url).toBe('http://localhost/api/v1/auth/login');
		expect(calledReq.method).toBe('POST');
		const sentBody = (await calledReq.json()) as {
			email: string;
			password: string;
			stayLoggedIn: boolean;
		};
		expect(sentBody).toEqual({
			email: 'curator@museum.org',
			password: 'SecretPass123!',
			stayLoggedIn: false
		});
	});

	it('shows error alert banner on 401 without navigating', async () => {
		const user = userEvent.setup();
		const fetchMock = vi.fn<typeof globalThis.fetch>().mockResolvedValue(
			new Response(
				JSON.stringify({
					type: 'https://museum-portal.local/problems/unauthorized',
					title: 'Unauthorized',
					status: 401,
					detail: 'Invalid email or password.'
				}),
				{ status: 401, headers: { 'Content-Type': 'application/problem+json' } }
			)
		);
		const { router } = renderWithRouter(fetchMock);

		await user.type(await screen.findByLabelText('Email'), 'curator@museum.org');
		await user.type(screen.getByLabelText('Password'), 'wrong');
		await user.click(screen.getByRole('button', { name: 'Sign in' }));

		const alert = await screen.findByRole('alert');
		expect(alert).toHaveTextContent('Invalid email or password.');
		await waitFor(() => {
			expect(router.state.location.pathname).toBe('/login');
		});
	});

	it('disables the submit button and shows loading label while request is in flight', async () => {
		const user = userEvent.setup();
		let resolveRequest!: (res: Response) => void;
		const fetchMock = vi.fn<typeof globalThis.fetch>().mockImplementation(
			() =>
				new Promise<Response>((resolve) => {
					resolveRequest = resolve;
				})
		);
		renderWithRouter(fetchMock);

		await user.type(await screen.findByLabelText('Email'), 'curator@museum.org');
		await user.type(screen.getByLabelText('Password'), 'SecretPass123!');
		await user.click(screen.getByRole('button', { name: 'Sign in' }));

		const submitButton = await screen.findByRole('button', { name: 'Signing in...' });
		expect(submitButton).toBeDisabled();

		resolveRequest(
			new Response(
				JSON.stringify({
					id: '11111111-1111-1111-1111-111111111111',
					email: 'curator@museum.org',
					displayName: 'Ada Lovelace',
					roles: ['curator']
				}),
				{ status: 200, headers: { 'Content-Type': 'application/json' } }
			)
		);

		expect(await screen.findByText('Admin Workspace')).toBeInTheDocument();
	});

	it('sends stayLoggedIn: true when the Stay logged in switch is toggled on', async () => {
		const user = userEvent.setup();
		const fetchMock = vi.fn<typeof globalThis.fetch>().mockResolvedValue(
			new Response(
				JSON.stringify({
					id: '11111111-1111-1111-1111-111111111111',
					email: 'curator@museum.org',
					displayName: 'Ada Lovelace',
					roles: ['curator']
				}),
				{ status: 200, headers: { 'Content-Type': 'application/json' } }
			)
		);
		renderWithRouter(fetchMock);

		await user.type(await screen.findByLabelText('Email'), 'curator@museum.org');
		await user.type(screen.getByLabelText('Password'), 'SecretPass123!');

		const stayLoggedInSwitch = screen.getByRole('switch', { name: 'Stay logged in' });
		expect(stayLoggedInSwitch).toHaveAttribute('aria-checked', 'false');
		await user.click(stayLoggedInSwitch);
		expect(stayLoggedInSwitch).toHaveAttribute('aria-checked', 'true');

		await user.click(screen.getByRole('button', { name: 'Sign in' }));

		expect(await screen.findByText('Admin Workspace')).toBeInTheDocument();
		const calledReq = fetchMock.mock.calls[0]?.[0] as Request;
		const sentBody = (await calledReq.json()) as {
			email: string;
			password: string;
			stayLoggedIn: boolean;
		};
		expect(sentBody).toEqual({
			email: 'curator@museum.org',
			password: 'SecretPass123!',
			stayLoggedIn: true
		});
	});
});
