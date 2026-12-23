import { RiBankLine } from '@remixicon/react';
import { createFileRoute, Link } from '@tanstack/react-router';
import { buttonVariants } from '@/components/ui/button';

export const Route = createFileRoute('/forgot-password')({
	ssr: false,
	component: ForgotPasswordPage
});

function ForgotPasswordPage() {
	return (
		<main className="flex min-h-screen flex-col items-center justify-center px-6 py-12">
			<div className="mx-auto flex w-full max-w-sm flex-col gap-6">
				<div className="flex flex-col items-center gap-2 text-center">
					<div className="border-border bg-muted flex size-9 items-center justify-center border">
						<RiBankLine className="text-foreground size-5" aria-hidden="true" />
					</div>
					<h1 className="text-xl font-semibold tracking-tight">Forgot password?</h1>
					<p className="text-muted-foreground text-xs">
						Self-service password resets are not enabled during Beta. Please contact a museum
						administrator to reset your staff credentials.
					</p>
				</div>

				<Link to="/login" className={buttonVariants({ variant: 'outline', className: 'w-full' })}>
					Back to sign in
				</Link>
			</div>
		</main>
	);
}
