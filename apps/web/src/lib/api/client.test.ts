import { describe, expect, it, vi } from 'vitest';
import { createApiClient } from './client';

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
});
