import { mutationOptions, queryOptions } from '@tanstack/react-query';
import { apiClient as defaultApiClient } from '@/lib/api/client';
import { extractProblemMessage, type LoginInput, type StaffMember } from './model';

export const authKeys = {
	all: ['auth'] as const,
	me: () => [...authKeys.all, 'me'] as const
};

export function meQueryOptions(client = defaultApiClient) {
	return queryOptions({
		queryKey: authKeys.me(),
		staleTime: 0,
		queryFn: async (): Promise<StaffMember | null> => {
			let result;
			try {
				result = await client.GET('/auth/me');
			} catch {
				throw new Error('Unable to reach the server. Please try again.');
			}

			if (result.response.status === 401) {
				return null;
			}

			if (result.error || !result.data) {
				throw new Error(extractProblemMessage(result.error, 'Unable to verify session.'));
			}

			return result.data;
		}
	});
}

export function loginMutationOptions(client = defaultApiClient) {
	return mutationOptions({
		mutationFn: async (input: LoginInput): Promise<StaffMember> => {
			let result;
			try {
				result = await client.POST('/auth/login', {
					body: {
						email: input.email,
						password: input.password,
						stayLoggedIn: input.stayLoggedIn
					}
				});
			} catch {
				throw new Error('Unable to reach the server. Please try again.');
			}

			if (result.error || !result.data) {
				throw new Error(extractProblemMessage(result.error));
			}

			return result.data;
		}
	});
}

export function logoutMutationOptions(client = defaultApiClient) {
	return mutationOptions({
		mutationFn: async (): Promise<void> => {
			let result;
			try {
				result = await client.POST('/auth/logout');
			} catch {
				throw new Error('Unable to reach the server. Please try again.');
			}

			if (!result.response.ok) {
				throw new Error('Unable to sign out. Please try again.');
			}
		}
	});
}
