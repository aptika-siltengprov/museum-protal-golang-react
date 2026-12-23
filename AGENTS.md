## Base rules

### Code comments

Write self-explanatory code through clear names and small functions. Omit all code comments (inline, block, JSDoc, GoDoc) unless the user explicitly asks; if a comment or tooling directive (`//go:generate`, `//nolint`, `// eslint-disable-next-line`) is unavoidable, ask the user first with the reason before adding it.

### Commands and verification

Run `make help` (source of truth: `Makefile`) for available targets.

- **Verification gate**: before reporting code changes done, run `make lint && make test` (or scoped `make lint-api test-api` / `make lint-web test-web` for single-app edits) and confirm every check passes.
- **Codegen**: run `make gen` after editing `api/openapi.yaml` or `apps/api/db/queries/*.sql`.
- **Tooling**: invoke Go dev tools (`sqlc`, `goose`, `oapi-codegen`, `air`, `golangci-lint`) through `make` targets (pinned in `.bin/` via `make tools`, not global `PATH`). Use `pnpm` for frontend commands and packages.

### Commits

Use Conventional Commits: `<type>(<scope>): <imperative summary>` (omit `(<scope>)` when repo-wide).

- **Types**: `feat`, `fix`, `refactor`, `test`, `docs`, `chore`, `perf`, `ci`.
- **Scopes**: `api`, `web`, `db`, `openapi`, or a module name (e.g. `exhibitions`, `auth`).
- **Subject**: lowercase imperative, no trailing period, ≤72 chars. Add a body only to explain *why*, and `Refs: <KEY>` or `Closes: <KEY>` in the footer when tied to a MeeAtWork Task.

## Reference docs

- **Coding standards**: before writing or editing files in `apps/web/`, `apps/api/`, `api/openapi.yaml`, or `apps/api/db/`, read `docs/agents/coding-standards.md` (React/no-`useEffect`, Go modules/DI/errors, contract-first codegen).
- **Stack boundary**: before adding dependencies or infrastructure, read `docs/STACK.md` to keep Beta scope separate from deferred Production components.
- **Domain docs**: before exploring or naming domain concepts, read `docs/agents/domain.md` (`GLOSSARY.md` + `docs/adr/`).
- **Issue tracker**: before creating, updating, or fetching issues, read `docs/agents/issue-tracker.md` (MeeAtWork Tasks via `meeatwork` skill; ask before falling back to `.scratch/<feature>/`).
- **Triage labels**: when assigning or mapping triage roles, read `docs/agents/triage-labels.md`.
