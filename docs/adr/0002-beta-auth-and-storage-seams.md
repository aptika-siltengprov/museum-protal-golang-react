# Beta auth and storage seams for Production readiness

For the Beta phase, authentication uses local email/password credentials backed by `alexedwards/scs` PostgreSQL sessions and custom RBAC, and file uploads use local filesystem storage. Both sit behind narrow Go interfaces (`internal/platform/`) so we can run local development and Beta with only PostgreSQL — deferring Keycloak/OIDC (`coreos/go-oidc`), S3-compatible object storage, and `imgproxy`/`libvips` until Production.

## Considered Options

- **Keycloak + MinIO + imgproxy from day one**: Matches the target Production stack immediately, but adds heavy local Docker overhead and slows Beta iteration before core features exist.
- **Throwaway Beta auth/storage without seams**: Fastest upfront, but forces rewrites across handlers and sessions when moving to OIDC and S3.

## Consequences

- `alexedwards/scs` (PostgreSQL session store) and custom RBAC are built in Beta and remain unchanged in Production; only the identity provider swaps from local password verification to OIDC Authorization Code + PKCE.
- Media URLs and file writes go through the `Storage` interface so swapping to S3 + `imgproxy` is isolated to one adapter.
- Frontend and API share one origin via Vite dev proxy (`/api/*`) in development and a reverse proxy in Production so session cookies and CSRF protection behave identically in both environments.
