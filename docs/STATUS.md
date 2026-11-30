# Status

Updated 2026-11-30.

## Current slice

**S1 init** (`docs/PLAN.md`). Tests: `init`. S0 is done: all three `cli` tests pass, and
`src/` has the module, command dispatch, `version`, `help`, exit codes, `--dir`, the
module/init precondition checks and a minimal syntactic route count for `scan`.

## Score

3 of 56 locked tests pass (tier 1: 3/31, tier 2: 0/25); 3 tier 3 drafts aren't counted.
`make score` prints the table; `docs/metrics/score.csv` keeps the history.

## Done

- 2026-11-09: the seed pack, written before any code: the spec, the plan, the locked acceptance
  suite (59 scripts, fixtures, golden files), the agent instructions and permissions, the
  Makefiles, CI and these docs. Written by Claude Opus 5.5 with the owner (`docs/AI-USE.md`).
- 2026-11-26: set-up finished. LM Studio 0.4.29 serves Qwen3.8 27B (IQ3_S) at 64K with a Q8_0
  KV cache to OpenCode V2 on the Mac over Tailscale; pins in `docs/STACK.md`, decisions D-013
  to D-017, Q2, Q3, Q6 and Q7 answered.
- 2026-11-30: S0 done (`docs/sessions/2026-11-30-S0-1.md`). `src/go.mod`, `cmd/flagwire`,
  command dispatch with per-command flag sets, `version` and `help`, exit codes 0 to 4, the
  `--dir` flag, module/init precondition checks (exit 4), and a minimal syntactic route count
  for `scan`. All three `cli` tests pass; score is 3 of 56.

## Next

S1 init (`docs/PLAN.md`): `flagwire.toml`, `flags.json`, `.gitignore`, checks before writing.
Tests: `init` (3).

## Blocked

Nothing.

## Questions

The coding agent writes here when a test or the spec looks wrong or unclear: which test, which
spec section, and why.

None yet.
