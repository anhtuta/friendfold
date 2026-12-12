---
paths:
  - "docs/**/*.md"
  - "backend/api/**"
  - "AGENTS.md"
  - ".claude/rules/**"
---

# Keep docs current

Docs are part of the product. A behavior change without a doc change is incomplete.

- Update the feature plan's data model, API list, and phase status in the **same PR** as the code. A finished phase is **Done**; never write PR links or numbers in plan docs.
- Update `backend/api/openapi.yaml` in the same PR as the endpoint (contract first: spec lands at the start of the PR, not as a leftover).
- Lasting decisions go to `docs/decisions/`; do not only mention them in the PR body.
- When you fix a bug, set its status to `Fixed` in its `docs/bugs/` file and in `docs/bugs/README.md`, in the **same PR**. Tech debt rows in `docs/tech-debt.md` become `Done`. No PR links, and no working attack steps (the repo is public).
- `docs/README.md` is the index — add a row when you add a doc.
- Do not edit root `README.md` unless the task explicitly asks; another change may already own it.
- Write concrete docs (tables, paths, column names). Do not add filler sections.
