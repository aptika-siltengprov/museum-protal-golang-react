import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { HomePage } from './index';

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
