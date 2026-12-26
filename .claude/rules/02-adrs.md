---
paths:
  - "docs/decisions/**"
---

# Architecture Decision Records

When a choice is expensive to reverse (language, datastore, ID format, module split, feed fan-out, auth scheme, cloud region), add `docs/decisions/NNNN-kebab-title.md`.

- Next number after the highest existing `NNNN`.
- Status: `Proposed` | `Accepted` | `Superseded by NNNN` | `Deprecated`.
- New ADRs start as **Proposed**. Do not mark **Accepted** until the owner has confirmed the decision. Agents may recommend an option in the Decision and Alternatives considered sections; they do not accept ADRs on their own.
- Required sections: Status, Date, Context, Decision, Consequences, Alternatives considered.
- Link the ADR from the feature plan that depends on it.
- Do not ADR a local rename or a library bump. Do not bury a new decision only in chat or a PR description. Include the draft ADR in the **plan PR** when a new feature needs one, and wait for owner confirmation before implementing it.

Seeded ADRs: 0001 Go, 0002 Next.js, 0003 Postgres+Redis, 0004 modular monolith, 0005 monorepo, 0006 Snowflake IDs, 0007 Tailwind CSS, 0008 dark theme, 0009 object storage, 0010 dual-row friendships and blocks, 0011 post photo access, 0012 feed reads from Postgres, 0013 SSE and Redis pub/sub for live updates, 0014 Postgres outbox for events. Proposed: 0015 dark and light themes, which would supersede 0008. Next number: 0016.
