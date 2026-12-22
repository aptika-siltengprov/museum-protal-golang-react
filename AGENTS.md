## Agent skills

### Issue tracker

Issues are MeeAtWork Tasks (via the `meeatwork` skill, Project matched by repo directory name). If MeeAtWork is unavailable or no Project matches, ask the user before falling back to local markdown under `.scratch/<feature>/`. See `docs/agents/issue-tracker.md`.

### Triage labels

Five canonical roles mapped to MeeAtWork Task statuses and title prefixes (no labels in MeeAtWork). See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` + `docs/adr/` at the repo root. See `docs/agents/domain.md`.
