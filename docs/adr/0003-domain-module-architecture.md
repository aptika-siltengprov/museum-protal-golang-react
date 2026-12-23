# Flat-file domain module architecture

We organize both backend (`apps/api`) and frontend (`apps/web`) around the domain concepts defined in `GLOSSARY.md` (`collections`, `artifacts`, `exhibitions`, `articles`, `events`, `staff`), using a flat-file layout inside each domain module rather than deeply nested layer subpackages.

## Context

`docs/adr/0001-modular-monolith-and-contract-first-api.md` established a modular monolith with `oapi-codegen` and `sqlc`. Without explicit boundary rules, generated HTTP DTOs and SQL row types tend to leak into business logic, and frontend routes accumulate domain logic that belongs across multiple pages.

## Decision

Both stacks organize feature code by domain concept with flat role-named files rather than layer subpackages (see `docs/agents/coding-standards.md` for the exact per-file import rules):

- **Backend (`apps/api/internal/modules/<domain>/`)**: single Go package per domain using `domain*.go`, `service*.go`, `repo*.go`, and `handler*.go` (omitting empty layers for simple endpoints like `health`). Strict OpenAPI handlers return generated RFC 9457 `*ApplicationProblemPlusJSONResponse` structs; router/middleware errors use `httpserver.WriteProblem`. Cross-module collaboration goes through narrow interfaces wired in `apps/api/cmd/api/main.go`.
- **Frontend (`apps/web/src/features/<domain>/`)**: flat files (`model.ts`, `queries.ts`, UI components, and `index.ts` as the public entry point) with thin `src/routes/` files and one-way dependency flow (`routes` -> `features` -> `lib`).

## Considered Options

- **Subpackages per layer (`domain/`, `app/`, `adapter/`)**: Stronger compiler separation per module, but adds package-naming boilerplate and extra mapping packages for a Beta-sized team.
- **Domain logic inside `src/routes/`**: Simpler for single-page features, but breaks down once a domain (such as **Exhibition** or **Artifact**) is shared across public pages and Admin CMS routes.

## Consequences

- Layer purity is enforced automatically in `make lint` via `depguard` in `apps/api/.golangci.yml` and `no-restricted-imports` in `apps/web/eslint.config.js`.
- New files in a backend module must follow the `domain*.go` / `service*.go` / `repo*.go` / `handler*.go` naming convention so linter file globs apply.
