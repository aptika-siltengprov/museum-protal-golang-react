# 02: Protected /admin session guard, sign-out and deactivation enforcement

**What to build:** Unauthenticated visitors trying to access `/admin` (or any nested `/admin/*` route) are redirected to `/login?redirect=...` without flashing protected UI, signed-in **Staff Members** see their display name, email, and assigned **Roles** on `/admin` with a working **"Sign out"** button, already-authenticated **Staff Members** visiting `/login` are redirected automatically to their safe relative `?redirect=` target or `/admin`, and any **Staff Member** deactivated while holding an active session is immediately locked out on their next session check.

**Blocked by:** 01: Staff Member provisioning and core credential login

**Status:** ready-for-agent

- [ ] Contract-first OpenAPI `GET /api/v1/auth/me` returns `200` with the active signed-in **Staff Member** payload (`id`, `email`, `displayName`, `roles`), or `401` RFC 9457 `ProblemDetails` when unauthenticated.
- [ ] When a signed-in **Staff Member** is deactivated (`is_active = false`) or no longer exists, `GET /api/v1/auth/me` destroys the server-side session and returns `401` RFC 9457 `ProblemDetails`.
- [ ] Contract-first OpenAPI `POST /api/v1/auth/logout` destroys the current server-side session and returns `204 No Content`.
- [ ] `/admin` (`ssr: false`) enforces authentication in `beforeLoad`, redirecting unauthenticated visitors to `/login?redirect=<current-path>` without flashing protected content.
- [ ] `/admin` displays the signed-in **Staff Member**'s display name, email, and assigned **Roles**, and provides a **"Sign out"** button that calls `POST /api/v1/auth/logout`, clears cached auth state, and redirects to `/login`.
- [ ] `/login` redirects already-authenticated **Staff Members** (and newly signed-in **Staff Members**) to a validated relative `?redirect=` target, rejecting external or protocol-relative URLs (such as `https://...` or `//...`) in favor of `/admin`.
- [ ] Automated tests verify `GET /auth/me` (active, unauthenticated, deactivated-after-login), `POST /auth/logout`, `/admin` redirect guard, `/login` already-authenticated redirect, safe `?redirect=` validation, and sign-out across both HTTP router and Vitest/Testing Library seams.
