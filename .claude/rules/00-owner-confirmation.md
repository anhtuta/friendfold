# Owner confirmation

Never implement without the owner's confirmation. Agents do **not** make product or design decisions on their own. If there is any open question, or anything difficult with more than one viable solution, **stop and ask the owner first**. Include a recommendation; the owner decides which option to use.

1. A new feature starts with **only** the plan PR (`docs/features/NN-*.md`, plus an ADR draft if needed). The plan lists every open question and design choice with options, the pros and cons of each, and a marked recommendation. Decisions start as **Proposed**, not **Decided**.
2. After opening the plan PR, **stop** and ask the owner to decide. Do not open implementation PRs until the owner has confirmed every decision; then record the chosen options in the plan and any ADR.
3. During implementation, any new open question or choice with multiple viable solutions also stops work: present the options plus a suggestion and wait for the owner's decision.
4. After all of the owner's decisions, continue with other PRs to implement the plan. **Each pull request does exactly one concern.** Stacked PRs state merge order. UI PRs embed real screenshots via Git LFS, with the main states in both themes. Frontend uses **pnpm**. Do not merge. Do not force-push.

Canonical text: [AGENTS.md](AGENTS.md) (Owner confirmation).
