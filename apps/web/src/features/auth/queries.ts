import { mutationOptions, queryOptions } from '@tanstack/react-query';
import { apiClient as defaultApiClient } from '@/lib/api/client';
import { extractProblemMessage, type LoginInput, type StaffMember } from './model';

export const authKeys = {
	all: ['auth'] as const,
	me: () => [...authKeys.all, 'me'] as const
};

async function sendRequest<T>(request: () => Promise<T>): Promise<T> {
	try {
		return await request();
	} catch {
		throw new Error('Unable to reach the server. Please try again.');
	}
}

export function meQueryOptions(client = defaultApiClient) {
	return queryOptions({
		queryKey: authKeys.me(),
		staleTime: 5_000,
		queryFn: async (): Promise<StaffMember | null> => {
			const result = await sendRequest(() => client.GET('/auth/me'));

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
			const result = await sendRequest(() =>
				client.POST('/auth/login', {
					body: {
						email: input.email,
						password: input.password,
						stayLoggedIn: input.stayLoggedIn
					}
				})
			);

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
			const result = await sendRequest(() => client.POST('/auth/logout'));

			if (!result.response.ok) {
				throw new Error('Unable to sign out. Please try again.');
			}
		}
	});
}
