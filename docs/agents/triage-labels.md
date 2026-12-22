# Triage Labels

MeeAtWork Tasks have no labels, so the five canonical roles map to Task `status` and a title/description prefix. (If the local-markdown fallback is in use, use the role string itself in the `Status:` line.)

| Role              | In MeeAtWork                              | Meaning                                  |
| ----------------- | ----------------------------------------- | ---------------------------------------- |
| `needs-triage`    | status `backlog`, no prefix               | Maintainer needs to evaluate this issue  |
| `needs-info`      | status `backlog`, title prefix `[needs-info]` | Waiting on reporter for more information |
| `ready-for-agent` | status `todo`, title prefix `[agent]`     | Fully specified, ready for an AFK agent  |
| `ready-for-human` | status `todo`, title prefix `[human]`     | Requires human implementation            |
| `wontfix`         | status `done`, archived, `[wontfix]` prefix | Will not be actioned                   |

When a skill mentions a role, apply the corresponding mapping.
