import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { describe, expect, it, vi } from 'vitest';
import { HomePage } from '@/routes/index';
import { createApiClient, healthQueryOptions } from './client';

describe('createApiClient', () => {
	it('requests /api/v1/health using the provided fetch', async () => {
		const mockFetch = vi.fn<typeof fetch>().mockResolvedValue(
			new Response(
				JSON.stringify({
					status: 'ok',
					database: 'up',
					version: '0.1.0',
					timestamp: '2026-12-23T00:00:00Z'
				}),
				{
					status: 200,
					headers: { 'content-type': 'application/json' }
				}
			)
		);

		const client = createApiClient({ baseUrl: 'http://api.local:8080', fetch: mockFetch });
		const { data, error } = await client.GET('/health');

		expect(error).toBeUndefined();
		expect(data?.status).toBe('ok');
		expect(data?.database).toBe('up');
		expect(mockFetch).toHaveBeenCalledTimes(1);
		const req = mockFetch.mock.calls[0]?.[0] as Request;
		expect(req.url).toBe('http://api.local:8080/api/v1/health');
	});

	it('throws problem detail when API returns an error', async () => {
		const mockFetch = vi.fn<typeof fetch>().mockResolvedValue(
			new Response(
				JSON.stringify({
					title: 'Service Unavailable',
					status: 503,
					detail: 'Database connection lost.'
				}),
				{
					status: 503,
					headers: { 'content-type': 'application/problem+json' }
				}
			)
		);

		const client = createApiClient({ baseUrl: 'http://api.local:8080', fetch: mockFetch });
		const options = healthQueryOptions(client);
		const queryClient = new QueryClient();

		await expect(queryClient.fetchQuery(options)).rejects.toThrow('Database connection lost.');
	});
});

describe('HomePage', () => {
	it('renders hydrated health data from TanStack Query cache', () => {
		const queryClient = new QueryClient({
			defaultOptions: { queries: { retry: false, enabled: false } }
		});
		queryClient.setQueryData(['health'], {
			status: 'ok',
			database: 'up',
			version: '0.1.0',
			timestamp: '2026-12-23T00:00:00Z'
		});

		render(
			<QueryClientProvider client={queryClient}>
				<HomePage />
			</QueryClientProvider>
		);

		expect(screen.getByText('Museum Portal')).toBeInTheDocument();
		expect(screen.getByText('Connected (DB: up)')).toBeInTheDocument();
		expect(screen.getByText('0.1.0')).toBeInTheDocument();
	});
});
