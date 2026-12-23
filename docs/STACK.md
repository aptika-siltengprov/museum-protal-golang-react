# Museum Portal — Technology Stack (Beta vs Production)

This document records the active **Beta** stack scaffolded in this repository and the **Production** components intentionally deferred until operational needs justify them. See [0001-modular-monolith-and-contract-first-api.md](adr/0001-modular-monolith-and-contract-first-api.md) and [0002-beta-auth-and-storage-seams.md](adr/0002-beta-auth-and-storage-seams.md) for rationale.

## Active Beta Stack

| Layer | Technology | Notes |
| --- | --- | --- |
| Architecture | Modular Monolith (`apps/api`, `apps/web`) | Monorepo managed with `pnpm` workspaces and root `Makefile` |
| API Contract | OpenAPI 3.0.3 (`api/openapi.yaml`) | Single source of truth for backend stubs and frontend types |
| Backend Language | Go (`museum-portal/api`) | Manual constructor DI in `cmd/api/main.go` |
| HTTP Server / Router | `net/http` + Chi | Request ID, security headers, RFC 9457 Problem Details |
| API Codegen (BE) | `oapi-codegen` v2 | Generates Chi server interfaces and models |
| API Docs | Scalar | Served at `/api/docs` |
| Config | `envconfig` | Typed environment configuration |
| Logging | `log/slog` | Text in dev, structured JSON in prod, stdout |
| Validation | `go-playground/validator` | Request and domain validation |
| Database | PostgreSQL 17 (`pgx/v5` + `pgxpool`) | Local via `docker-compose.yml` |
| Queries / Migrations | `sqlc` + `Goose` | Explicit SQL in `apps/api/db/` |
| Sessions | `alexedwards/scs` (`pgxstore`) | Server-side sessions stored in PostgreSQL |
| File Storage | Local disk behind `Storage` interface | `apps/api/internal/platform/storage` |
| Frontend Framework | TanStack Start + React 19 (SSR via Nitro) | TypeScript strict mode, TanStack Router file-based routing |
| Styling & UI | Tailwind CSS 4 + `shadcn/ui` | Remix Icon (`@remixicon/react`) |
| Server State / Queries | TanStack Query v5 + `@tanstack/react-router-ssr-query` | Automatic SSR dehydration/hydration |
| Validation / Dates | Zod + `date-fns` | Shared client/server validation & formatting |
| API Client (FE) | `openapi-fetch` + `openapi-react-query` + `openapi-typescript` | Same-origin `/api/*` via Vite dev proxy |
| Backend Tests & Lint | `testing`, `testify`, `httptest`, `-race`, `golangci-lint` | Pinned in repo-local `.bin/` via `make tools` |
| Frontend Tests & Lint | Vitest, Testing Library (`@testing-library/react`), `tsc --noEmit`, ESLint, Prettier | Run via `pnpm --filter web ...` |
| Hot Reload | Air (Go) + Vite 8 (TanStack Start) | Configured in `apps/api/.air.toml` and `apps/web/vite.config.ts` |

## Deferred to Production / Later Feature Slices

| Category | Technology | When to Introduce |
| --- | --- | --- |
| Identity Provider | Keycloak / OIDC (`coreos/go-oidc`, `golang.org/x/oauth2`) | When moving **Staff Member** login from local credentials to SSO |
| Object Storage | S3-compatible storage (MinIO / R2 / S3) | Swap behind the `Storage` interface before production deploy |
| Image Processing | `imgproxy` or `libvips` | When serving optimized **Artifact** and **Exhibition** media |
| Background Jobs | River | When introducing async jobs or scheduled publishing |
| Distributed Cache | Redis / Valkey + SSR response caching | When traffic justifies shared caching |
| Search Engine | PostgreSQL FTS + `pg_trgm` (later Meilisearch if needed) | First search feature slice |
| Rich Text & Forms | `@tiptap/react`, `react-hook-form` + `@hookform/resolvers`, `@tanstack/react-table`, `bluemonday` | First Admin CMS slice (**Article** / **Exhibition** editing) |
| i18n | Paraglide JS | When multi-language support is required (Beta is single-language) |
| Observability | Sentry, OpenTelemetry, Pino, Prometheus/Grafana/Loki/Tempo | Production hardening |
| Extended Testing | Testcontainers, Mockery, Go Fuzzing, Playwright, MSW, k6, Lighthouse CI, axe-core | As feature slices and CI mature |
| Security & Ops | Trivy, Gitleaks, Renovate, `govulncheck`, Lefthook, rate limiting, Bruno | CI / production hardening |
