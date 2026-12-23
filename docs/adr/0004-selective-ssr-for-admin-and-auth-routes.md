# Selective SSR for admin and auth routes

We run a single TanStack Start frontend (`apps/web`) with Selective SSR: public museum routes (`/`, and future collection, exhibition, article, and event pages) remain fully server-rendered, while internal and authentication routes (`/admin/*`, `/login`, and `/forgot-password`) configure `ssr: false` as client-only SPA routes.

## Considered Options

- **Full SSR on all routes**: Uniform rendering mode, but forces server-side cookie forwarding to the Go API on every protected navigation and adds unnecessary SSR complexity for authenticated internal pages that do not need SEO.
- **Separate `apps/admin` SPA**: Hard build separation, but adds a second frontend deployment, duplicate Vite/TanStack tooling, and shared UI package overhead for a Beta-sized team.

## Consequences

- Public museum routes keep full SSR for SEO and fast initial paint without downloading admin dashboard bundles, since TanStack Router code-splits `ssr: false` route subtrees.
- `/admin/*`, `/login`, and `/forgot-password` communicate directly with `/api/*` from the browser using `HttpOnly` session cookies over the shared origin (see `docs/adr/0002-beta-auth-and-storage-seams.md`).
- Protected route guards (`beforeLoad`) run strictly in the browser and redirect unauthenticated visitors to `/login?redirect=...` before rendering protected UI.
