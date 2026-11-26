# Status

Updated 2026-11-26.

## Current slice

**S0 Skeleton and CLI** (`docs/PLAN.md`). Tests: `cli`. Nothing in `src/` exists yet.

## Score

0 of 56 locked tests pass (31 tier 1, 25 tier 2); 3 tier 3 drafts aren't counted. `make score`
prints the table; `docs/metrics/score.csv` keeps the history.

## Done

- 2026-11-09: the seed pack, written before any code: the spec, the plan, the locked acceptance
  suite (59 scripts, fixtures, golden files), the agent instructions and permissions, the
  Makefiles, CI and these docs. Written by Claude Opus 5.5 with the owner (`docs/AI-USE.md`).
- 2026-11-26: set-up finished. LM Studio 0.4.29 serves Qwen3.8 27B (IQ3_S) at 64K with a Q8_0
  KV cache to OpenCode V2 on the Mac over Tailscale; pins in `docs/STACK.md`, decisions D-013
  to D-017, Q2, Q3, Q6 and Q7 answered.

## Next

S0, the first coding session (`docs/PLAN.md`).

## Blocked

Nothing.

## Questions

The coding agent writes here when a test or the spec looks wrong or unclear: which test, which
spec section, and why.

None yet.
