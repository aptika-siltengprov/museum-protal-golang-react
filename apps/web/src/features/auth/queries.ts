import { mutationOptions } from '@tanstack/react-query';
import { apiClient as defaultApiClient } from '@/lib/api/client';
import { extractProblemMessage, type LoginInput, type StaffMember } from './model';

export const authKeys = {
	all: ['auth'] as const,
	me: () => [...authKeys.all, 'me'] as const
};

export function loginMutationOptions(client = defaultApiClient) {
	return mutationOptions({
		mutationFn: async (input: LoginInput): Promise<StaffMember> => {
			let result;
			try {
				result = await client.POST('/auth/login', {
					body: {
						email: input.email.trim(),
						password: input.password,
						stayLoggedIn: false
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
