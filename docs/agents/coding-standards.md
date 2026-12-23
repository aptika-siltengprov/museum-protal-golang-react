# Coding Standards

Apply every rule in the sections matching the files you touch. Universal rules (code comments, verification commands, commits) live in `AGENTS.md`.

## Contract-first and generated code

- **Spec first**: start every API change in `api/openapi.yaml`, then run `make gen` so backend stubs and frontend types stay in sync (see `docs/adr/0001-modular-monolith-and-contract-first-api.md`).
- **Generated outputs**: regenerate `apps/api/internal/gen/**`, `apps/web/src/lib/api/schema.d.ts`, and `apps/web/src/routeTree.gen.ts` from their sources (`make gen` or Vite router codegen); never hand-edit them.
- **Vendored UI primitives**: treat `apps/web/src/components/ui/**` as generated `shadcn/ui` primitives managed by the `shadcn` CLI; never hand-edit files in this folder.

## Frontend (`apps/web/`)

### State and effects (avoid `useEffect`)

Reach for React 19 and TanStack primitives instead of effects:

- **Derived values**: compute directly during render instead of syncing into `useState`.
- **Server data**: prefetch in TanStack Router `loader` via `context.queryClient.ensureQueryData(...)` and read with `useQuery`.
- **User actions**: run side effects in event handlers or `useMutation` callbacks.
- **State resets**: remount with a `key` prop when props or route params change.

Reserve `useEffect` strictly for synchronizing with an external non-React system (DOM APIs, browser subscriptions, third-party widgets) when none of the above applies.

### Domain feature structure

Organize domain code in flat files under `apps/web/src/features/<domain>/` using names from `GLOSSARY.md` (see `docs/adr/0003-domain-module-architecture.md`). Omit empty files for trivial features rather than creating pass-through boilerplate:

- **`model.ts` (and `model.*.ts`)**: pure domain types, Zod schemas, and helpers. Must not import React, TanStack, `@/lib/api`, or `@/routes`.
- **`queries.ts`**: TanStack Query options and mutations wrapping `@/lib/api`.
- **`index.ts`**: public entry point. External imports must target `@/features/<domain>` rather than internal files.
- **Thin routes (`src/routes/`)**: keep route files limited to route definitions, `loader` prefetching, and composing feature components. Dependency flow is one-way: `routes` -> `features` -> `lib`.

### API client and stack

- **Typed API calls**: call backend endpoints through `apiClient` / `$api` in `apps/web/src/lib/api/` (which handles browser same-origin `/api/*` and SSR `API_BASE_URL` centrally). Avoid raw `fetch` or hardcoded backend origins in routes and features.
- **UI and utilities**: validate with `zod`, format dates with `date-fns`, style with Tailwind CSS 4 + `shadcn/ui`, and use `@remixicon/react` for icons.
- **Use `shadcn/ui` cleanly**: do not hand-edit files under `apps/web/src/components/ui/`. Prefer built-in `variant` and `size` props over ad-hoc visual overrides on interactive primitives; apply layout and container adjustments through utility classes or wrapper elements where needed.

## Backend (`apps/api/`)

- **Flat-file domain modules and manual DI**: place feature code in isolated packages under `apps/api/internal/modules/<domain>/` using names from `GLOSSARY.md` and wire dependencies explicitly in `apps/api/cmd/api/main.go`. Avoid DI containers and package-level mutable state (see `docs/adr/0003-domain-module-architecture.md`). Omit layers that would be empty pass-throughs (for example, `health` only needs `handler.go`):
  - `domain.go` (`domain_*.go`): pure entities, value objects, invariants, sentinel errors, and repository interfaces (no `net/http`, `pgx`, `internal/gen/db`, or `internal/gen/openapi`).
  - `service.go` (`service_*.go`): use cases depending only on domain types, repository interfaces, and `internal/platform/` seams (no `net/http`, `pgx`, `internal/gen/openapi`, or `internal/gen/db`).
  - `repo.go` (`repo_*.go`): maps `internal/gen/db` (`sqlc`) models to and from domain types.
  - `handler.go` (`handler_*.go`): implements `openapi.StrictServerInterface`, mapping `internal/gen/openapi` DTOs to and from domain types and returning generated RFC 9457 `*ApplicationProblemPlusJSONResponse` structs on errors.
  - Modules never import another module's repository or query another module's tables directly.
- **Explicit SQL**: define queries in `apps/api/db/queries/` for `sqlc` and schema changes as Goose migrations in `apps/api/db/migrations/`. Do not introduce an ORM.
- **HTTP errors**: return generated RFC 9457 `*ApplicationProblemPlusJSONResponse` responses from strict OpenAPI handlers; use `httpserver.WriteProblem` for router and middleware errors.
- **Platform seams**: use `apps/api/internal/platform/session` (`*scs.SessionManager`) for sessions and `apps/api/internal/platform/storage.Storage` (interface) for file uploads, and place future identity-provider verification behind an interface so Beta-to-Production swaps stay isolated (see `docs/adr/0002-beta-auth-and-storage-seams.md`).
