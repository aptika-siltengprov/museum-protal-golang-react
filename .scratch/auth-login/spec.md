# Staff Member Authentication & Login

Status: ready-for-agent

## Problem Statement

Museum **Staff Members** currently have no way to authenticate into the Museum Portal, and there is no protected internal administration area separate from the public museum site. Without **Staff Member** authentication and session management, internal management features for **Collections**, **Artifacts**, **Exhibitions**, **Articles**, and **Events** cannot be safely built or exposed, and there is no way to distinguish authenticated museum employees from public visitors or revoke access when a **Staff Member** is deactivated.

## Solution

Deliver an end-to-end **Staff Member** authentication vertical slice covering PostgreSQL persistence for **Staff Members** and **Roles**, contract-first OpenAPI authentication endpoints backed by PostgreSQL server-side sessions, a CLI tool to provision initial **Staff Members**, and a minimalist login experience inspired by `shadcn` `login-05`. **Staff Members** sign in with their email and password, can toggle password visibility, can opt into staying logged in across browser restarts, can follow a reset-password link to administrator-assisted recovery instructions, and land in a protected `/admin` shell while the public portal remains server-rendered and unaffected.

## User Stories

1. As a **Staff Member**, I want to visit `/login` and sign in with my email and password, so that I can access internal museum management tools.
2. As a **Staff Member**, I want my email address to be matched case-insensitively and trimmed of accidental leading or trailing whitespace, so that minor typing differences do not block me from signing in.
3. As a **Staff Member**, I want to toggle password visibility with a show/hide button inside the password input, so that I can verify what I typed without exposing my password by default.
4. As a **Staff Member** using a screen reader or keyboard navigation, I want the password visibility toggle to have a clear accessible label that reflects its current state ("Show password" / "Hide password"), so that I can operate it reliably without sight.
5. As a **Staff Member**, I want the "Forgot password?" link positioned above the password input aligned with the Password label, so that I can find password recovery help right where I expect it.
6. As a **Staff Member** who forgot my password, I want clicking "Forgot password?" to take me to a `/forgot-password` page explaining how to contact a museum administrator to reset my credentials, so that I know the right recovery process during Beta without hitting a dead link.
7. As a **Staff Member** on `/forgot-password`, I want a clear link back to `/login`, so that I can return to sign in once my credentials are ready.
8. As a **Staff Member** on a shared museum workstation, I want the "Stay logged in" switch to default to Off and issue a browser-session cookie that clears when the browser closes (with a 24-hour server cap), so that my session does not linger after I leave the workstation.
9. As a **Staff Member** on my personal work device, I want to turn the "Stay logged in" switch On to receive a persistent 30-day session cookie, so that I do not have to re-authenticate every day.
10. As a **Staff Member**, I want a clean, distraction-free login form without social login buttons, public sign-up links, or legal footer clutter, so that the page clearly belongs to internal museum staff.
11. As a **Staff Member**, I want immediate inline validation feedback if I submit an empty or malformed email or an empty password, so that I can fix input mistakes before a network request is sent.
12. As a **Staff Member**, I want to see a clear loading/disabled submit state while my login request is in flight, so that I know the form is submitting and do not accidentally submit twice.
13. As a **Staff Member**, I want to see a clear error alert banner when authentication fails or the server is unavailable, so that I know why sign-in did not succeed.
14. As a **Staff Member** who entered a protected URL directly while signed out, I want to be redirected to `/login?redirect=<original-path>` and automatically returned to my intended page after signing in, so that I do not lose my place.
15. As a **Staff Member** who visits `/login` directly without a `redirect` parameter, I want to land on `/admin` after signing in, so that I immediately enter the internal workspace.
16. As a **Staff Member**, I want any unsafe external `redirect` parameter (such as an absolute URL or protocol-relative URL) to be ignored in favor of `/admin`, so that I am protected against open-redirect phishing links.
17. As an already-authenticated **Staff Member** visiting `/login`, I want to be redirected automatically to my safe `redirect` target or `/admin`, so that I do not see a redundant login form.
18. As an unauthenticated visitor requesting `/admin` or any nested `/admin/*` route, I want to be redirected to `/login?redirect=...` without flashing protected UI, so that internal museum tools remain private.
19. As an authenticated **Staff Member** on `/admin`, I want to see my display name, email, and assigned **Roles**, so that I can confirm which identity and permissions I am signed in with.
20. As an authenticated **Staff Member**, I want to click "Sign out" from `/admin` to invalidate my server-side session and return to `/login`, so that nobody else can reuse my session on that browser.
21. As a security-conscious **Staff Member**, I want my session token to be renewed upon login, so that pre-existing session tokens cannot be exploited for session fixation.
22. As a museum administrator, I want deactivated **Staff Members** (`is_active = false`) to be rejected at login with the same generic error as invalid credentials, so that account status and valid emails cannot be enumerated.
23. As a museum administrator, I want an already-signed-in **Staff Member** whose account is deactivated to be rejected on their next session check (`GET /auth/me`) and have their session invalidated, so that revoking access takes effect immediately even for 30-day persistent sessions.
24. As a museum administrator, I want failed logins for unknown emails to execute a constant-time dummy password hash check and return the same generic `401` response as wrong passwords, so that attackers cannot enumerate valid **Staff Member** emails via response text or timing.
25. As a museum administrator, I want state-changing cookie-authenticated endpoints (`POST /auth/login`, `POST /auth/logout`, and future admin writes) protected against cross-origin request forgery via `Origin` / `Sec-Fetch-Site` verification paired with `SameSite=Lax` cookies, so that malicious third-party sites cannot forge authenticated actions.
26. As a museum administrator or developer setting up a new environment, I want canonical **Roles** (`administrator`, `curator`, `editor`) seeded automatically by database migrations, so that RBAC foundations exist from the start.
27. As a museum administrator or developer, I want an idempotent CLI seed command to create an initial **Staff Member** with an Argon2id-hashed password and assigned **Role**, so that credentials are never hardcoded in production SQL migrations.
28. As a public museum visitor browsing `/` and future public portal pages, I want public routes to remain fully server-rendered without downloading admin dashboard bundles, so that public pages stay fast and SEO-friendly.
29. As a museum engineer planning for Production, I want local password verification isolated behind a narrow platform authentication interface and `password_hash` nullable in the database, so that swapping to Keycloak/OIDC later does not require rewriting sessions, handlers, or **Staff Member** persistence.

## Implementation Decisions

### Domain & Module Architecture
- Separate backend responsibilities into two domain modules plus a platform seam, keeping modules decoupled and wired manually at startup:
  - **`staff` module**: owns **Staff Member** and **Role** domain entities, sentinel errors, and PostgreSQL persistence (`sqlc` queries and repository).
  - **`auth` module**: owns login, logout, and current-session (`me`) use cases and strict OpenAPI HTTP handlers. It reads **Staff Members** and their **Roles** solely through a narrow `StaffReader` interface implemented by `staff` (never importing `staff`'s repository or querying its tables directly).
  - **`platform/auth` seam**: defines a narrow credential-verification interface (with an Argon2id local password hasher/verifier implementation for Beta) so Production OIDC can swap in without rewriting `auth` handlers or sessions.

### Database Schema & Seeding
- Add a PostgreSQL migration creating:
  - `staff_members`: UUID primary key, unique case-insensitive normalized `email` (stored lowercase and trimmed), `display_name`, nullable `password_hash` (allowing future OIDC-only **Staff Members**), `is_active` boolean defaulting to `true`, and `created_at` / `updated_at` timestamps.
  - `roles`: UUID primary key, unique `name`, and `description`, seeded in the migration with the canonical **Roles** from the glossary (`administrator`, `curator`, `editor`).
  - `staff_member_roles`: many-to-many join table linking `staff_member_id` and `role_id` with cascading deletes and composite primary key, supporting one or more **Roles** per **Staff Member**.
- Provide an idempotent Go CLI seed command (invoked via a `make seed` target) that creates or updates an initial **Staff Member** using Argon2id password hashing and assigns the requested **Role** (defaulting to `administrator`), keeping credentials out of SQL migrations.

### API Contract (Contract-First OpenAPI)
- Extend the OpenAPI 3.0.3 contract under `/api/v1` and regenerate backend stubs and frontend types before wiring handlers:
  - `POST /auth/login`: accepts `{ email, password, stayLoggedIn }`. Returns `200 OK` with a `StaffMember` payload (`id`, `email`, `displayName`, `roles`) so the frontend can hydrate its auth state without an extra round-trip. Returns `422 Unprocessable Entity` (RFC 9457 `ProblemDetails`) on validation failure and generic `401 Unauthorized` (`"Invalid email or password."`) on unknown email, wrong password, or inactive **Staff Member**.
  - `POST /auth/logout`: destroys the current server-side session and returns `204 No Content`.
  - `GET /auth/me`: verifies the active session and confirms the **Staff Member** still exists and has `is_active = true`; returns `200 OK` with the `StaffMember` payload, or destroys the session and returns `401 Unauthorized` (`ProblemDetails`) if unauthenticated or deactivated.

### Sessions, "Stay Logged In", and Security
- Build on the existing `alexedwards/scs` PostgreSQL session manager:
  - Always renew the session token upon successful login to prevent session fixation.
  - **Stay logged in = Off**: issue a non-persistent browser-session cookie (cleared when the browser closes) with a 24-hour server-side lifetime cap.
  - **Stay logged in = On**: issue a persistent cookie with a 30-day lifetime (configurable via environment variable, e.g., remember-me lifetime hours).
  - Keep `HttpOnly: true`, `SameSite=Lax`, `Path: "/"`, and environment-driven `Secure`.
- On missing email during login, run a constant-time dummy Argon2id verification against a precomputed hash before returning `401` to mitigate timing-based email enumeration.
- Add cross-origin request forgery (CSRF) middleware to the HTTP router enforcing `Sec-Fetch-Site` / `Origin` checks on state-changing HTTP methods (`POST`, `PUT`, `PATCH`, `DELETE`), complementing `SameSite=Lax` cookies under the single-origin `/api/*` proxy.
- Normalize email inputs (trim whitespace + lowercase) before lookup and validation.

### Frontend Topology & Selective SSR
- Keep a **single** TanStack Start frontend application with **Selective SSR**:
  - Public routes (`/`, and future museum collection/exhibition/article/event pages) remain fully server-rendered for SEO and fast initial paint.
  - `/admin/*`, `/login`, and `/forgot-password` configure `ssr: false` (client-only SPA routes), giving automatic bundle code-splitting so public visitors never download dashboard code, and letting the browser send `HttpOnly` session cookies directly without SSR cookie-forwarding plumbing.
  - Record this Selective SSR decision as ADR-0004 during implementation if helpful for future contributors.

### Frontend Auth Feature, Routes & `login-05` UI
- Create an `auth` frontend feature module (`model`, `queries`, UI components, public barrel export) keeping route files thin:
  - `model`: pure Zod schemas for login input validation and safe relative redirect validation (rejecting external URLs, protocol-relative `//` URLs, and non-path values, falling back to `/admin`).
  - `queries`: TanStack Query options for `GET /auth/me` and mutations for `POST /auth/login` and `POST /auth/logout` via the typed OpenAPI client, updating/clearing the `['auth', 'me']` cache on login/logout.
- Add required `shadcn/ui` primitives (`input`, `label`, `switch`, and field/helper primitives as needed) via the `shadcn` CLI without hand-editing vendored primitives.
- Adapt the `shadcn` `login-05` minimalist centered layout (no card border, no social login buttons, no self-signup link, no Terms/Privacy footer):
  - Centered museum icon badge, **"Museum Portal"** heading, and **"Sign in with your staff credentials"** subtitle.
  - `Email` field with label and `autoComplete="email"`.
  - `Password` label on the left aligned with a **"Forgot password?"** link on the right (navigating to `/forgot-password`), directly above the password input.
  - Password input (`autoComplete="current-password"`) with an inline show/hide icon button using Remix Icon (`RiEyeLine` / `RiEyeOffLine`) and accessible `aria-label` toggling between `"Show password"` and `"Hide password"`.
  - **"Stay logged in"** `shadcn` `Switch` (default **Off**) placed between the password input and the full-width **"Sign in"** submit button.
  - Client-side Zod validation displaying inline field errors, plus an alert banner displaying `401` / server error messages from `ProblemDetails`. Avoid `useEffect` and avoid adding `react-hook-form`.
- Routes:
  - `/login` (`ssr: false`): `beforeLoad` checks current session and redirects already-authenticated **Staff Members** to the validated `?redirect=` target or `/admin`.
  - `/forgot-password` (`ssr: false`): simple guidance page instructing the **Staff Member** to contact a museum administrator to reset their password, with a link back to `/login`.
  - `/admin` (`ssr: false`): protected layout/index shell whose `beforeLoad` checks current session and redirects unauthenticated requests to `/login?redirect=<current-path>`, rendering the signed-in **Staff Member**'s details, assigned **Roles**, and a **"Sign out"** button.

## Testing Decisions

Good tests verify externally observable behavior through public boundaries — HTTP responses, cookies, redirects, and rendered DOM interactions — without asserting on internal helper calls, private state, or mocked hooks.

### 1. Backend Primary Seam — HTTP Router (`NewRouter` + `httptest`)
- **Modules covered**: HTTP router CSRF middleware, `scs` session middleware (using its built-in in-memory store), OpenAPI strict routing and validation, `auth` handlers and service, and `platform/auth` Argon2id verification.
- **Test double**: a single in-memory `StaffReader` stub at the `auth` ↔ `staff` interface boundary.
- **Behaviors verified**:
  - Successful login returns `200` with `StaffMember` JSON, sets `HttpOnly`/`SameSite=Lax` cookie, and renews the session token.
  - `stayLoggedIn: false` sets a browser-session cookie (no `Max-Age`/`Expires`); `stayLoggedIn: true` sets a persistent 30-day cookie.
  - Wrong password, unknown email, and inactive **Staff Member** all return identical generic `401` RFC 9457 `ProblemDetails`.
  - Invalid payload returns `422` RFC 9457 `ProblemDetails`.
  - `GET /auth/me` returns `200` for an active signed-in **Staff Member**, `401` when unauthenticated, and `401` (invalidating the session) if the **Staff Member** becomes inactive after login.
  - `POST /auth/logout` returns `204` and subsequent `GET /auth/me` returns `401`.
  - Cross-origin `POST` requests failing `Origin`/`Sec-Fetch-Site` checks are rejected by CSRF middleware.
- **Prior art**: follows the existing `health` module HTTP router test pattern using `NewRouter` and `httptest` with a narrow stub interface.

### 2. Backend Persistence & Seeding Seam — PostgreSQL
- **Modules covered**: SQL migrations, `staff` repository (`sqlc` queries), and the `seed` CLI logic.
- **Behaviors verified** (run when `DATABASE_URL` is configured, skipped cleanly otherwise):
  - Migration seeds `administrator`, `curator`, and `editor` **Roles**.
  - Case-insensitive unique email constraint on `staff_members` and many-to-many `staff_member_roles` retrieval.
  - Seed CLI creates a **Staff Member** whose Argon2id hash verifies and is idempotent on re-run.

### 3. Frontend Primary Seam — Rendered UI + Injected `fetch` (`Vitest` + Testing Library)
- **Modules covered**: `auth` feature (`model`, `queries`, login form component) and `/login`, `/forgot-password`, and `/admin` route guards/flows.
- **Test double**: stub `fetch` injected via the existing `createApiClient({ fetch })` seam speaking the OpenAPI HTTP contract — no mocking of React hooks or internal components.
- **Behaviors verified**:
  - Login form renders expected controls without social buttons, self-signup, or Terms/Privacy links; `Stay logged in` defaults to Off.
  - Password visibility toggle switches input type between `password` and `text` and updates accessible label.
  - Client-side Zod validation blocks submission and displays inline errors on invalid/empty inputs.
  - Submitting valid credentials sends `{ email, password, stayLoggedIn }` and navigates to a safe relative `?redirect=` or `/admin`, rejecting external open-redirect URLs.
  - `401` response renders the error alert banner without navigating.
  - Unauthenticated access to `/admin` redirects to `/login?redirect=...`; already-authenticated access to `/login` redirects to `/admin`; clicking "Sign out" calls `POST /auth/logout` and returns to `/login`.
- **Prior art**: follows the existing home page Vitest + Testing Library test pattern using `QueryClientProvider`.

## Out of Scope

- Public visitor accounts, self-registration ("Sign up"), and Terms of Service / Privacy Policy pages.
- Social / OAuth login providers (Apple, Google, etc.).
- Keycloak / OIDC identity provider integration (deferred to Production per ADR-0002; only the narrow seam and nullable `password_hash` are prepared now).
- Email / SMTP delivery and self-service password reset token flows.
- Admin UI for creating, editing, deactivating, or assigning **Roles** to **Staff Members**.
- Fine-grained RBAC route/action permission enforcement beyond storing and returning each **Staff Member**'s assigned **Roles**.
- Login rate limiting and persistent account lockout (deferred to Production/CI hardening).
- Separate `apps/admin` frontend deployment or shared workspace UI packages.

## Further Notes

- **Glossary alignment**: **Staff Member** and **Role** are already defined in the project glossary and used consistently throughout this spec; no glossary edits are required.
- **ADR alignment**: Builds directly on the modular monolith and contract-first API architecture (ADR-0001), Beta local auth behind platform seams with single-origin cookie proxy (ADR-0002), and flat-file domain modules (ADR-0003). Consider capturing Selective SSR (`ssr: false` on `/admin/*`, `/login`, `/forgot-password`) as ADR-0004 when implementing.
