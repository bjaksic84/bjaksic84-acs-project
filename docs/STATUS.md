# Status

Updated 2026-12-05.

## Current slice

**S4 Flags in use** (`docs/PLAN.md`). Tests: `scan-flags`. S3 is done: all three
`scan-routes` tests pass, and `scan` reports route candidates from `(*http.ServeMux).Handle/HandleFunc`,
`net/http` package functions, registrar signatures and route-table entries, with id, kind,
method, path, handler, via and func per candidate.

## Score

12 of 56 locked tests pass (tier 1: 12/31, tier 2: 0/25); 3 tier 3 drafts aren't counted.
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
- 2026-12-01: S1 done (`docs/sessions/2026-12-01-S1-1.md`). `flagwire init`: writes
  `flagwire.toml` from the fixed template (module from go.mod, flags package defaulting to
  `internal/flags` or `flags`, overridable with `--flags-package`), an empty `flags.json`
  manifest kept as-is when already valid, and `.flagwire/` in `.gitignore`; every check runs
  before any write; `--force` rewrites the config. All three `init` tests pass; score is 6 of
  56.
- 2026-12-01: S2 done (`docs/sessions/2026-12-01-S2-1.md`). `flagwire scan` loads the module's
  packages with type information (x/tools go/packages, `-mod=readonly`, per-file syntax
  fallback), finds env toggles — `os.Getenv`/`os.LookupEnv`, calls through variables of lookup
  function type, boolean rules 1–4 including values flowing through assigned variables — and
  CLI-flag toggles (`flag.Bool`/`BoolVar`, `FlagSet` variants); prints the spec 6.3.4 JSON
  document with `--json` or a plain listing, warns on stderr when packages fail to type-check,
  and writes `.flagwire/scan.json` when that directory exists. All three `scan-env` tests pass;
  score is 9 of 56.
- 2026-12-05: S3 done (`docs/sessions/2026-12-05-S3-1.md`). `scan` reports route candidates
  from `(*http.ServeMux).Handle`/`HandleFunc`, `net/http` package functions, registrar
  signatures (no results, string first, handler second) and route-table entries (keyed and
  unkeyed, in functions and package variables); each candidate has id, kind, method, path,
  handler, via and func, duplicate ids get `#2` in file,line order, and the list is sorted
  by id in byte order. `flagwire init` now also creates the `.flagwire/` working directory.
  All three `scan-routes` tests pass; score is 12 of 56.

## Next

S4 Flags in use (`docs/PLAN.md`): OpenFeature, LaunchDarkly, Unleash and flagwire's own
flag checks, from syntax. Spec: 6.3.3. Tests: `scan-flags` (3).

## Blocked

Nothing.

## Questions

The coding agent writes here when a test or the spec looks wrong or unclear: which test, which
spec section, and why.

None yet.
