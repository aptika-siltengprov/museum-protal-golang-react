import type { PageServerLoad } from './$types';
import { createApiClient, getServerApiBaseUrl } from '$lib/api/client';

export const load: PageServerLoad = async ({ fetch }) => {
	const api = createApiClient({ baseUrl: getServerApiBaseUrl(), fetch });

	try {
		const { data, error } = await api.GET('/health');
		if (error || !data) {
			return {
				health: null,
				errorMessage: error?.detail ?? 'API returned an unavailable status.'
			};
		}
		return {
			health: data,
			errorMessage: null
		};
	} catch {
		return {
			health: null,
			errorMessage: 'Unable to reach the Museum Portal API.'
		};
	}
};
