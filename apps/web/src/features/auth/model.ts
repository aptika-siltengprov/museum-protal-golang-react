import { z } from 'zod';

export const loginSchema = z.object({
	email: z
		.string()
		.trim()
		.min(1, 'Email is required.')
		.email('Please enter a valid email address.'),
	password: z.string().min(1, 'Password is required.'),
	stayLoggedIn: z.boolean().default(false)
});

export type LoginInput = z.infer<typeof loginSchema>;

export interface StaffMember {
	id: string;
	email: string;
	displayName: string;
	roles: string[];
}

export interface ProblemDetailsLike {
	detail?: string;
	title?: string;
}

export function extractProblemMessage(
	error: ProblemDetailsLike | undefined,
	fallback = 'Unable to sign in. Please try again.'
): string {
	return error?.detail?.trim() || error?.title?.trim() || fallback;
}

export function resolveSafeRedirect(raw?: string): string {
	const value = raw?.trim();
	if (!value || !value.startsWith('/') || value.startsWith('//') || value.startsWith('/\\')) {
		return '/admin';
	}
	if (/^\/login(?:[/?#]|$)/.test(value)) {
		return '/admin';
	}
	return value;
}
