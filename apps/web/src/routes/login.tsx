import { createFileRoute, useNavigate } from '@tanstack/react-router';
import { LoginForm } from '@/features/auth';

export const Route = createFileRoute('/login')({
	ssr: false,
	component: LoginPage
});

function LoginPage() {
	const navigate = useNavigate();

	return (
		<main className="flex min-h-screen flex-col items-center justify-center px-6 py-12">
			<LoginForm onSuccess={() => void navigate({ to: '/admin' })} />
		</main>
	);
}
