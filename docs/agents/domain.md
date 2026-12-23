# Domain Docs

Before exploring or naming domain concepts, read:

- **`GLOSSARY.md`** at the repo root for canonical domain terms and avoided synonyms.
- **`docs/adr/`** for architecture decisions touching the area you're working in.

## Conventions

- **Use glossary terms**: name modules, types, routes, issues, and tests using the terms in `GLOSSARY.md`. If a needed concept is missing, either reconsider the term or note it for `/domain-modeling`.
- **Flag ADR conflicts**: if a proposal contradicts an existing ADR, surface it explicitly rather than silently overriding (e.g., _Contradicts ADR-0002, worth reopening because…_).
