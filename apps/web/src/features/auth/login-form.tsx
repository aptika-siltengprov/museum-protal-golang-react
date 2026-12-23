import { RiBankLine, RiErrorWarningFill, RiEyeLine, RiEyeOffLine } from '@remixicon/react';
import { useMutation, useQueryClient } from '@tanstack/react-query';
import { Link } from '@tanstack/react-router';
import { useState, type FormEvent } from 'react';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { apiClient as defaultApiClient } from '@/lib/api/client';
import { loginSchema, type StaffMember } from './model';
import { authKeys, loginMutationOptions } from './queries';

export interface LoginFormProps {
	client?: typeof defaultApiClient;
	onSuccess?: (staff: StaffMember) => void;
}

interface FieldErrors {
	email?: string;
	password?: string;
}

export function LoginForm({ client = defaultApiClient, onSuccess }: LoginFormProps) {
	const queryClient = useQueryClient();
	const [email, setEmail] = useState('');
	const [password, setPassword] = useState('');
	const [stayLoggedIn, setStayLoggedIn] = useState(false);
	const [showPassword, setShowPassword] = useState(false);
	const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});

	const loginMutation = useMutation({
		...loginMutationOptions(client),
		onSuccess: (staff) => {
			queryClient.setQueryData(authKeys.me(), staff);
			onSuccess?.(staff);
		}
	});

	function handleSubmit(event: FormEvent<HTMLFormElement>) {
		event.preventDefault();
		const parsed = loginSchema.safeParse({ email, password, stayLoggedIn });
		if (!parsed.success) {
			const nextErrors: FieldErrors = {};
			for (const issue of parsed.error.issues) {
				if (issue.path[0] === 'email' && !nextErrors.email) {
					nextErrors.email = issue.message;
				}
				if (issue.path[0] === 'password' && !nextErrors.password) {
					nextErrors.password = issue.message;
				}
			}
			setFieldErrors(nextErrors);
			return;
		}

		setFieldErrors({});
		loginMutation.mutate(parsed.data);
	}

	const serverError = loginMutation.error instanceof Error ? loginMutation.error.message : null;

	return (
		<div className="mx-auto flex w-full max-w-sm flex-col gap-6">
			<div className="flex flex-col items-center gap-2 text-center">
				<div className="border-border bg-muted flex size-9 items-center justify-center border">
					<RiBankLine className="text-foreground size-5" aria-hidden="true" />
				</div>
				<h1 className="text-xl font-semibold tracking-tight">Museum Portal</h1>
				<p className="text-muted-foreground text-xs">Sign in with your staff credentials</p>
			</div>

			{serverError ? (
				<Alert variant="destructive">
					<RiErrorWarningFill />
					<AlertDescription>{serverError}</AlertDescription>
				</Alert>
			) : null}

			<form onSubmit={handleSubmit} noValidate className="flex flex-col gap-4">
				<div className="flex flex-col gap-1.5">
					<Label htmlFor="login-email">Email</Label>
					<Input
						id="login-email"
						name="email"
						type="email"
						autoComplete="email"
						placeholder="curator@museum.org"
						value={email}
						onChange={(e) => {
							setEmail(e.target.value);
							if (fieldErrors.email) {
								setFieldErrors((prev) => ({ ...prev, email: undefined }));
							}
						}}
						aria-invalid={Boolean(fieldErrors.email)}
						aria-describedby={fieldErrors.email ? 'login-email-error' : undefined}
						disabled={loginMutation.isPending}
					/>
					{fieldErrors.email ? (
						<p id="login-email-error" className="text-destructive text-xs">
							{fieldErrors.email}
						</p>
					) : null}
				</div>

				<div className="flex flex-col gap-1.5">
					<div className="flex items-center justify-between">
						<Label htmlFor="login-password">Password</Label>
						<Link
							to="/forgot-password"
							className="text-muted-foreground hover:text-foreground text-xs underline-offset-4 hover:underline"
						>
							Forgot password?
						</Link>
					</div>
					<div className="relative">
						<Input
							id="login-password"
							name="password"
							type={showPassword ? 'text' : 'password'}
							autoComplete="current-password"
							className="pr-9"
							value={password}
							onChange={(e) => {
								setPassword(e.target.value);
								if (fieldErrors.password) {
									setFieldErrors((prev) => ({ ...prev, password: undefined }));
								}
							}}
							aria-invalid={Boolean(fieldErrors.password)}
							aria-describedby={fieldErrors.password ? 'login-password-error' : undefined}
							disabled={loginMutation.isPending}
						/>
						<Button
							type="button"
							variant="ghost"
							size="icon-xs"
							className="text-muted-foreground hover:text-foreground absolute top-1/2 right-1 -translate-y-1/2"
							onClick={() => setShowPassword((prev) => !prev)}
							aria-label={showPassword ? 'Hide password' : 'Show password'}
							aria-pressed={showPassword}
							disabled={loginMutation.isPending}
						>
							{showPassword ? <RiEyeOffLine /> : <RiEyeLine />}
						</Button>
					</div>
					{fieldErrors.password ? (
						<p id="login-password-error" className="text-destructive text-xs">
							{fieldErrors.password}
						</p>
					) : null}
				</div>

				<div className="flex items-center gap-2">
					<Switch
						id="stay-logged-in"
						checked={stayLoggedIn}
						onCheckedChange={setStayLoggedIn}
						disabled={loginMutation.isPending}
					/>
					<Label htmlFor="stay-logged-in" className="font-normal">
						Stay logged in
					</Label>
				</div>

				<Button type="submit" className="w-full" disabled={loginMutation.isPending}>
					{loginMutation.isPending ? 'Signing in...' : 'Sign in'}
				</Button>
			</form>
		</div>
	);
}
