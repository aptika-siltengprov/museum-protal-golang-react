# Flat-file domain module architecture

We organize both backend (`apps/api`) and frontend (`apps/web`) around the domain concepts defined in `GLOSSARY.md` (`collections`, `artifacts`, `exhibitions`, `articles`, `events`, `staff`), using a flat-file layout inside each domain module rather than deeply nested layer subpackages.

## Context

`docs/adr/0001-modular-monolith-and-contract-first-api.md` established a modular monolith with `oapi-codegen` and `sqlc`. Without explicit boundary rules, generated HTTP DTOs and SQL row types tend to leak into business logic, and frontend routes accumulate domain logic that belongs across multiple pages.

## Decision

### Backend (`apps/api/internal/modules/<domain>/`)

Each domain lives in a single Go package with role-named flat files:

- `domain.go` (and `domain_*.go`): entities, value objects, invariants, sentinel errors, and repository interfaces. Pure Go; no imports of `net/http`, `pgx`, `internal/gen/db`, or `internal/gen/openapi`.
- `service.go` (and `service_*.go`): use cases orchestrating domain types, repository interfaces, and `internal/platform/` seams. No imports of `net/http`, `internal/gen/openapi`, or `internal/gen/db`.
- `repo.go` (and `repo_*.go`): PostgreSQL adapter mapping `internal/gen/db` (`sqlc`) models to and from domain types.
- `handler.go` (and `handler_*.go`): HTTP adapter mapping `internal/gen/openapi` DTOs to and from domain types and translating domain errors via `httpserver.WriteProblem`.

Modules do not import each other's repositories or query another module's tables directly; cross-module collaboration happens through narrow interfaces wired in `apps/api/cmd/api/main.go`.

### Frontend (`apps/web/src/features/<domain>/`)

Each domain lives under `src/features/<domain>/` with flat files:

- `model.ts` (and `model.*.ts`): pure domain types, Zod schemas, and domain helpers. No React, TanStack, `@/lib/api`, or `@/routes` imports.
- `queries.ts`: TanStack Query options and mutations wrapping `@/lib/api`.
- UI component files (e.g. `card.tsx`, `form.tsx`): feature-specific components.
- `index.ts`: public entry point. External code (routes and other features) imports only from `@/features/<domain>`, never internal files.

`src/routes/` stays thin: route definitions, TanStack Router `loader` prefetching, and page composition. Dependency flow is strictly one-way: `routes` -> `features` -> `lib`.

## Considered Options

- **Subpackages per layer (`domain/`, `app/`, `adapter/`)**: Stronger compiler separation per module, but adds package-naming boilerplate and extra mapping packages for a Beta-sized team.
- **Domain logic inside `src/routes/`**: Simpler for single-page features, but breaks down once a domain (such as **Exhibition** or **Artifact**) is shared across public pages and Admin CMS routes.

## Consequences

- Layer purity is enforced automatically in `make lint` via `depguard` in `apps/api/.golangci.yml` and `no-restricted-imports` in `apps/web/eslint.config.js`.
- New files in a backend module must follow the `domain*.go` / `service*.go` / `repo*.go` / `handler*.go` naming convention so linter file globs apply.
