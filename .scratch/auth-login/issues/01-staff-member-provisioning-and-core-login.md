# 01: Staff Member provisioning and core credential login

**What to build:** A **Staff Member** can be provisioned in PostgreSQL with an assigned **Role** and Argon2id-hashed password via an idempotent seed CLI, then visit `/login` in the browser, enter their email and password (with an inline show/hide visibility toggle), authenticate against the backend session API, receive an `HttpOnly` `SameSite=Lax` session cookie, and land on `/admin`.

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] Database migration creates `staff_members` (UUID primary key, case-insensitive unique normalized `email`, `display_name`, nullable `password_hash`, `is_active` boolean defaulting to `true`, timestamps), `roles` (seeded with `administrator`, `curator`, and `editor`), and many-to-many `staff_member_roles`.
- [ ] A narrow platform authentication seam provides Argon2id password hashing and verification so local credentials remain isolated from Production OIDC.
- [ ] The `staff` domain module owns **Staff Member** and **Role** persistence (`sqlc` queries and repository) and exposes a narrow `StaffReader` interface consumed by the `auth` module.
- [ ] An idempotent `make seed` CLI command creates or updates an initial **Staff Member** with an Argon2id-hashed password and assigned **Role** (no hardcoded credentials in SQL migrations).
- [ ] Contract-first OpenAPI `POST /api/v1/auth/login` accepts `{ email, password }` (and optional `stayLoggedIn`), normalizes email (trimmed and lowercased), renews the `scs` session token on success, and returns `200` with the signed-in **Staff Member** payload (`id`, `email`, `displayName`, `roles`).
- [ ] Unknown email, wrong password, or inactive **Staff Member** (`is_active = false`) all return identical generic `401` RFC 9457 `ProblemDetails` (`"Invalid email or password."`), running a constant-time dummy Argon2id check when the email is not found; malformed payloads return `422` RFC 9457 `ProblemDetails`.
- [ ] `/login` (`ssr: false`) renders the minimalist `login-05` adaptation (museum icon badge, **"Museum Portal"** heading, **"Sign in with your staff credentials"** subtitle; no social login buttons, no self-signup link, no Terms/Privacy footer) with `Email` and `Password` inputs, inline Remix Icon show/hide password toggle (`aria-label` toggling between `"Show password"` and `"Hide password"`), client-side Zod validation errors, loading submit state, `401`/server error alert banner, and redirect to `/admin` on success.
- [ ] Automated tests cover the HTTP router seam (`httptest` + in-memory `scs` + `StaffReader` stub), the PostgreSQL persistence/seed seam (when `DATABASE_URL` is configured), and the frontend rendered UI + `createApiClient({ fetch })` seam in Vitest + Testing Library, with lint and tests passing.
