# Feature NN: Title

**Status:** Not started  
**Owner:** (team / agent filling this in)  
**Plan version:** 1

> Copy this file to `docs/features/NN-short-name.md`. Number `NN` is build order. Open a **plan-only PR** first. Do not start implementation until the owner has confirmed every decision in this plan. Then implement **one phase per PR**, in order, and update statuses when a phase ships.

## Goal

One paragraph: what a user (or operator) can do when this feature is done, and why it exists.

## Scope

### In scope

- Bullet list of capabilities that will ship in this feature's phases.

### Out of scope

- Explicit non-goals (including things a reader might assume). Point at a later feature if known.

## User stories

- As a **role**, I want **action**, so that **outcome**.

## Functional requirements

| ID | Requirement |
| --- | --- |
| F-nn-01 | … |

## Data model

Postgres tables this feature owns. Column types, nullability, unique constraints, and indexes. IDs are Snowflake `BIGINT` unless noted. JSON still serializes them as strings.

### `table_name`

| Column | Type | Notes |
| --- | --- | --- |
| `id` | `BIGINT PK` | Snowflake |

Indexes:

- `table_name_pkey` on `(id)`
- …

Redis keys, if any: `namespace:{id}` → type, TTL, who writes/reads.

## API endpoints

All paths under `/v1`. Auth: session cookie unless marked public.

| Method | Path | Auth | Purpose |
| --- | --- | --- | --- |
| `POST` | `/v1/...` | user | … |

Update `backend/api/openapi.yaml` **before** implementing each row.

## Frontend pages / components

| Route or component | Responsibility |
| --- | --- |
| `/...` | … |

## Non-functional and scaling considerations

Latency, pagination, caching, expected row growth, shard key, what happens at 100M users. Tie numbers back to [00-project-overview.md](../00-project-overview.md) NFRs.

## Security and privacy

Authz matrix, validation, rate limits, personal data collected, retention. Hidden resources return 404.

## Dependencies on other features

- Requires: …
- Enables: …

## Implementation phases

Each phase is one PR. Do not start phase 1 until the owner has confirmed every open question in this plan. Do not start phase N+1 until N is shipped.

### Phase 1 — title

**Status:** Not started  
**PR:** —

Work:

- …

Acceptance:

- [ ] …

### Phase 2 — title

**Status:** Not started  
**PR:** —

Work:

- …

Acceptance:

- [ ] …

## Testing plan

- Unit: …
- Handler / API: …
- Frontend: …
- Abuse / authz cases: …

## Open questions

List every open question and design choice that has more than one viable solution. Decisions start as **Proposed**. Do not mark them **Decided** until the owner confirms. Agents recommend; the owner decides. Do not pick a default and implement.

### Q1 — short title

**Status:** Proposed

**Context:** Why this choice exists and who it affects.

| Option | Pros | Cons |
| --- | --- | --- |
| A — … | … | … |
| B — … | … | … |

**Recommendation:** Option A, because …

After the owner decides, set **Status:** Decided — option X (and link the ADR if one exists).
