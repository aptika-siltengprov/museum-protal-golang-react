import createClient from 'openapi-fetch';
import type { paths } from './schema';

export function createApiClient(options?: { baseUrl?: string; fetch?: typeof globalThis.fetch }) {
	const baseUrl = (options?.baseUrl ?? '').replace(/\/$/, '') + '/api/v1';
	return createClient<paths>({
		baseUrl,
		fetch: options?.fetch
	});
}

export function getServerApiBaseUrl(): string {
	return (process.env.API_BASE_URL ?? 'http://localhost:8080').replace(/\/$/, '');
}
