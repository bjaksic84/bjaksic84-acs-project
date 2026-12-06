# Status

Updated 2026-12-06.

## Current slice

**S6 The flags package** (`docs/PLAN.md`). Tests: none of its own; unit tests render
the golden cases. S5 is done: all three `propose` tests pass — `flagwire propose
--no-llm` groups route candidates by first path segment and boolean env toggles by
their cleaned names into features, merges them by key, and writes
`.flagwire/proposals.json` (created if missing), with `--json` for the JSON document.

## Score

18 of 56 locked tests pass (tier 1: 18/31, tier 2: 0/25); 3 tier 3 drafts aren't counted.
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
- 2026-12-06: S4 done (`docs/sessions/2026-12-06-S4-1.md`). `scan` reports flag uses:
  OpenFeature, LaunchDarkly and Unleash calls matched by import path plus method table
  (spec 6.3.3), and flagwire's generated flags package calls when `flagwire.toml` names
  one (spec 6.3.4). Keys resolve from string literals, same-package consts and consts
  selected from imported packages; uses are grouped by flag id (`sdk:key`) and sorted by
  file then line. All three `scan-flags` tests pass; score is 15 of 56.
- 2026-12-06: S5 done (`docs/sessions/2026-12-06-S5-1.md`). `flagwire propose --no-llm`
  groups findings into features (spec 6.4): route candidates by first path segment
  (excluded segments skipped), boolean env toggles by cleaned name (leading
  FEATURE_/ENABLE_/FF_/FLAG_ and trailing _ENABLED/_ENABLE stripped, then slugified),
  merged by key, descriptions as "Routes under /S (N routes)" / "N routes" /
  "Existing toggle NAME", features sorted by key, printed as `<key>  <description>`
  or the JSON document with `--json`; `.flagwire/proposals.json` is always written.
  All three `propose` tests pass; score is 18 of 56.

## Next

S6 The flags package (`docs/PLAN.md`): generate `flags.go` and `setup.go` (and later
`setup_ofrep.go`) from the manifest. Spec: 8. Tests: none of its own — unit tests in
`src/` render the golden cases in `tests/golden/flags/` (start with `admin`). The
`apply` scripts fail until S7.

## Blocked

Nothing.

## Questions

The coding agent writes here when a test or the spec looks wrong or unclear: which test, which
spec section, and why.

None yet.
