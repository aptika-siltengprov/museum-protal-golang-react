# Modular monolith with contract-first OpenAPI and sqlc

We build the Museum Portal as a monorepo (`apps/api` in Go, `apps/web` in TanStack Start / React) with a modular monolith backend and `api/openapi.yaml` as the single API contract, generating server stubs via `oapi-codegen` and TypeScript types/clients via `openapi-typescript` + `openapi-fetch`. Database access uses `pgx/v5` + `sqlc` + `Goose` migrations rather than an ORM so SQL stays explicit, type-safe, and easy to optimize for PostgreSQL features like FTS and `pg_trgm`.

## Considered Options

- **ORM (GORM / Ent)**: Faster initial CRUD, but hides SQL behavior, complicates PostgreSQL-specific queries, and adds abstraction overhead.
- **Separate repos or code-first API**: Easier to start without a spec step, but allows frontend and backend types to drift silently.

## Consequences

- Every API change starts in `api/openapi.yaml` followed by code generation (`make gen`).
- Backend features live in isolated packages under `apps/api/internal/modules/` wired via manual constructor injection in `cmd/api/main.go`.
