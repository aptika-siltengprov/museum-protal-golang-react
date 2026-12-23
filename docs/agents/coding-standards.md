# Coding Standards

Apply every rule in the sections matching the files you touch. Universal rules (code comments, verification commands, commits) live in `AGENTS.md`.

## Contract-first and generated code

- **Spec first**: start every API change in `api/openapi.yaml`, then run `make gen` so backend stubs and frontend types stay in sync (see `docs/adr/0001-modular-monolith-and-contract-first-api.md`).
- **Generated outputs**: regenerate `apps/api/internal/gen/**`, `apps/web/src/lib/api/schema.d.ts`, and `apps/web/src/routeTree.gen.ts` from their sources (`make gen` or Vite router codegen); never hand-edit them.

## Frontend (`apps/web/`)

### State and effects (avoid `useEffect`)

Reach for React 19 and TanStack primitives instead of effects:

- **Derived values**: compute directly during render instead of syncing into `useState`.
- **Server data**: prefetch in TanStack Router `loader` via `context.queryClient.ensureQueryData(...)` and read with `useQuery`.
- **User actions**: run side effects in event handlers or `useMutation` callbacks.
- **State resets**: remount with a `key` prop when props or route params change.

Reserve `useEffect` strictly for synchronizing with an external non-React system (DOM APIs, browser subscriptions, third-party widgets) when none of the above applies.

### API client and stack

- **Typed API calls**: call backend endpoints through the generated `openapi-fetch` / `openapi-react-query` helpers in `apps/web/src/lib/api/` using same-origin `/api/*` paths. Avoid raw `fetch` or hardcoded backend origins.
- **UI and utilities**: validate with `zod`, format dates with `date-fns`, style with Tailwind CSS 4 + `shadcn/ui`, and use `@remixicon/react` for icons.

## Backend (`apps/api/`)

- **Module isolation and manual DI**: place feature code in isolated packages under `apps/api/internal/modules/<feature>/` and wire dependencies explicitly in `apps/api/cmd/api/main.go`. Avoid DI containers and package-level mutable state.
- **Explicit SQL**: define queries in `apps/api/db/queries/` for `sqlc` and schema changes as Goose migrations in `apps/api/db/migrations/`. Do not introduce an ORM.
- **HTTP errors**: write error responses as RFC 9457 Problem Details via `httpserver.WriteProblem`.
- **Platform seams**: route session management and file storage through `apps/api/internal/platform/` interfaces (`session`, `Storage`) so Beta-to-Production swaps stay isolated (see `docs/adr/0002-beta-auth-and-storage-seams.md`).

## Stack scope

- **Beta boundary**: keep implementations within the Active Beta stack in `docs/STACK.md`; introduce Production-deferred services or libraries (Keycloak, S3, Redis, River, etc.) only when the task explicitly asks for them.
