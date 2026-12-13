# Plan first

Friendfold is built from written plans, not from improvised tickets in chat. Owner confirmation is mandatory: see [00-owner-confirmation.md](.claude/rules/00-owner-confirmation.md).

1. Before writing application code, open the matching plan in `docs/features/` (see `docs/features/_TEMPLATE.md`). If the plan does not exist, write **only** that plan PR first (`docs/features/NN-*.md`, plus an ADR draft if needed). List every open question with options, pros and cons, and a marked recommendation; decisions start as **Proposed**. **Stop** after opening the plan PR and ask the owner to confirm every decision. Do not open implementation PRs until then.
2. Implement phases in listed order. Each phase's acceptance criteria must be met before starting the next. **Each pull request does exactly one concern.** If a phase has more than one distinct concern, split it into stacked PRs (state the merge order in each description) rather than landing one large phase PR. Prefer multiple small PRs over one big PR.
3. When you finish implementing a phase (code + tests + docs), set its status to **Done** in the same PR, even while that PR is still open. A phase is only **Not started** or **Done**. **Never put PR links or numbers in plan docs** (no `**PR:**` line; links go stale). Update the feature **Status** (`Not started` → `In progress (phase N)` → `Done`) when the last required phase is Done.
4. Do not start feature N+1 while feature N still has phases that are not Done that N+1 depends on (dependencies are listed in each plan).
5. If implementation disagrees with the plan, change the plan (and add an ADR in `docs/decisions/` when the choice is lasting) instead of quietly diverging. New questions mid-implementation still require the owner's decision before you pick a path.

**Bugs and tech debt** do not need a feature plan. Defects live in `docs/bugs/` (`BUG-NN`), weak patterns in `docs/tech-debt.md` (`TD-NN`). Fix one per PR, with a regression test for a bug. Do not start while a decision is **Proposed** or still needs the owner. Document unrelated bugs you find instead of fixing them in the same PR.

Start every implementation task by reading `docs/00-project-overview.md` and the relevant feature plan. Do not modify root `README.md` unless the task explicitly says to.

This is a real product. Do not add out-of-scope features (messaging, groups, stories, mobile apps) that are not in a plan.
