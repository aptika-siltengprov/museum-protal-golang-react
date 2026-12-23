# Issue tracker: MeeAtWork Tasks (default), local markdown (fallback)

Issues live as **Tasks** (with **Subtasks**) in MeeAtWork, via the `meeatwork` skill (`~/.agents/skills/meeatwork/`). Server: `MEEATWORK_URL` (currently `http://localhost:8085`).

## Resolving the Project

Match the basename of `git rev-parse --show-toplevel` (`museum-protal-golang-react`) exactly against `GET /api/projects`. Require one match. If none or several, ask the user.

## Conventions

- One Task per issue; a spec is a Task whose `descriptionMarkdown` holds the spec, and tickets are separate Tasks linking to it.
- Task `type`: `feature` | `bug` | `chore`. `status`: `backlog` | `todo` | `in_progress` | `testing` | `done`.
- Triage roles map to statuses/prefixes below (the API has no labels).
- Blocking: write `Blocked by: KEY-1, KEY-2` at the top of the description.
- Comments: append under a `## Comments` heading in `descriptionMarkdown`.

## When a skill says "publish to the issue tracker"

`POST /api/projects/<id>/tasks` via the skill's `scripts/api.py`.

## When a skill says "fetch the relevant ticket"

`GET /api/tasks/<KEY>` (e.g. `WEB-23`).

## Fallback: unavailable MeeAtWork

If the API is unreachable (401 expired key, server down) or no matching Project exists, **do not silently fall back**. Ask the user whether to use local markdown, then use `.scratch/<feature>/` (spec at `spec.md`, tickets at `issues/NN-<slug>.md`, `Status:` line, `Blocked by:` line, `## Comments` heading).

Note: a stale `MEEATWORK_AGENT_KEY` in the shell overrides `scripts/.env`. On a 401, retry with `env -u MEEATWORK_AGENT_KEY -u MEEATWORK_URL python3 ...`.

## Triage roles

MeeAtWork Tasks have no labels, so the five canonical roles map to Task `status` and a title/description prefix. (When using the local-markdown fallback, write the role string itself in the `Status:` line.)

| Role              | In MeeAtWork                                | Meaning                                  |
| ----------------- | ------------------------------------------- | ---------------------------------------- |
| `needs-triage`    | status `backlog`, no prefix                 | Maintainer needs to evaluate this issue  |
| `needs-info`      | status `backlog`, title prefix `[needs-info]` | Waiting on reporter for more information |
| `ready-for-agent` | status `todo`, title prefix `[agent]`       | Fully specified, ready for an AFK agent  |
| `ready-for-human` | status `todo`, title prefix `[human]`       | Requires human implementation            |
| `wontfix`         | status `done`, archived, `[wontfix]` prefix | Will not be actioned                     |
