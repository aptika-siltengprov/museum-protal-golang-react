import { queryOptions } from '@tanstack/react-query';
import createFetchClient from 'openapi-fetch';
import createClient from 'openapi-react-query';
import type { paths } from './schema';

export function getServerApiBaseUrl(): string {
	const env = typeof process !== 'undefined' ? process.env : undefined;
	return (env?.API_BASE_URL ?? 'http://localhost:8080').replace(/\/$/, '');
}

export function createApiClient(options?: { baseUrl?: string; fetch?: typeof globalThis.fetch }) {
	const defaultBaseUrl = typeof window === 'undefined' ? getServerApiBaseUrl() : '';
	const baseUrl = (options?.baseUrl ?? defaultBaseUrl).replace(/\/$/, '') + '/api/v1';
	return createFetchClient<paths>({
		baseUrl,
		fetch: options?.fetch
	});
}

export const apiClient = createApiClient();
export const $api = createClient(apiClient);

export function healthQueryOptions(client = apiClient) {
	return queryOptions({
		queryKey: ['health'] as const,
		queryFn: async () => {
			const { data, error } = await client.GET('/health');
			if (error || !data) {
				throw new Error(error?.detail ?? 'API returned an unavailable status.');
			}
			return data;
		},
		retry: false
	});
}
