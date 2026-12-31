# Status

Updated 2026-12-31 (S11b done; S20 is next).

## Current slice

**S20 the terminal look** (`docs/PLAN.md`): on a terminal, flagwire's lines get colour and signs, and
steps show what is past and what runs now (section 4); a pipe gets the same bytes as before. It has
no acceptance tests of its own: the scripts read pipes, and every one that passes must still pass.
Comes after S11b, before S12, for the demo (D-075, D-077). The owner looks at it on his terminal.

## Score

54 of 56 locked tests pass (tier 1: 31/31, tier 2: 23/25); 3 tier 3 drafts aren't counted.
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
- 2026-12-07: S6 done (`docs/sessions/2026-12-07-S6-1.md`). `src/internal/gen` renders
  the generated flags package from the manifest (spec 8): `flags.go` with one const per
  key (kebab to PascalCase, sorted, trailing description comment) plus the fixed
  `client`/`Enabled`/`Gate`/`GateFunc` tail; `setup.go` with the `envNames` map
  (`env_prefix` + key upper, `-` to `_`, sorted) plus the fixed tail; and
  `setup_ofrep.go` only when `ofrep` is a configured provider. Templates are embedded
  and the output is run through `go/format`. Unit tests in `src/internal/gen` render all
  11 golden `flags.go`/`setup.go` cases and the standalone `setup_ofrep.go`
  byte-identically. No acceptance tests of its own; score stays 18 of 56.
- 2026-12-07: S7-1 stopped by the owner after more than four hours (`docs/sessions/2026-12-07-S7-1.md`).
  Committed, each after `make check`: `91152a8` (`scan` ignores flag method calls on other
  receivers), `0dd6ee6` (plain `propose` without a model uses the heuristic), `6161c71` (empty
  keys left out), `79131bc` (section 8's key check; line breaks in descriptions become spaces).
  The uncommitted `apply.go` draft never built and was discarded. S7 is split into S7a to S7f
  (D-047). Score unchanged: 18 of 56.
- 2026-12-08: S7a done (`docs/sessions/2026-12-08-S7a-1.md`). `apply`'s two argument forms
  and its preconditions in 6.5's order run before any change: unknown feature (exit 2),
  unknown candidate id from a fresh scan (exit 2), a toggles-only feature names `adopt`
  (exit 2), both gates and prints the `note:` line, the manifest's keys pass the section 8
  check (exit 2 on failure), and the working tree must be clean outside `.flagwire/`
  (exit 1, `--allow-dirty`; outside a git repo `--no-commit` is needed). New packages
  `internal/manifest` (reads `flags.json`) and the `apply` dispatch in `internal/cli`
  (`apply.go`), with unit tests for both. `apply/advanced-preconditions` passes; score is
  19 of 56. Committed `22d0ec5`.
- 2026-12-08: S7b done (`docs/sessions/2026-12-08-S7b-1.md`). `internal/rewrite` gates the
  sites in one Go file: wraps each candidate's handler with `flags.Gate` (an
  `http.Handler`) or `flags.GateFunc` (a function), splicing at the handler's byte offsets
  back to front; adds the generated flags package's import (named `flags`, or
  `featureflags` if that name is taken); and gofmts the file (9.3). A site already wrapped
  for the same key is left alone. `scan.Candidate` now carries the handler's offsets and
  whether the site takes a function in `json:"-"` fields, so `scan.json` is unchanged.
  Verified by unit tests in `src/internal/rewrite` gating the shop and lectures fixtures per
  key and comparing cmpgo-style against the goldens, plus a function-typed registrar and
  table field for `GateFunc`; the lectures test rescans between keys (a stub flags package
  in the tmp copy) so offsets stay fresh. No acceptance tests of its own; score stays 19 of 56. Committed `652e138`.
- 2026-12-08: S7c done (`docs/sessions/2026-12-08-S7c-1.md`). `internal/rewrite` fixed in
  three places, one commit each: `GateFile` now takes each site with its key and edits the
  original bytes in a single back-to-front pass (the lectures test no longer rescans
  between keys or needs a stub flags package); "taken in the file" for the import name
  covers any declared `flags` identifier — package-level and local, not just imports; and
  the generated package is always `package flags`, so a bare import of the flags path
  already present in a file is named `flags` whatever the path's last element. Then
  `bootstrap.go`: `flags.Setup()` becomes the first statement of `func main()` in the main
  file it is given, skipped when it already calls it (choosing the mains is left to S7d,
  D-052), with the import added when missing. Unit tests in
  `src/internal/rewrite` compare cmpgo-style against the goldens; no acceptance test of
  its own. Score unchanged: 19 of 56. Committed `8f452d0`, `fab859f`, `dd8a8a0`,
  `b1f7d56`.
- 2026-12-08: S7d done (`docs/sessions/2026-12-08-S7d-1.md`). The agent committed the
  carried fixes (flags of any type kept in `flags.json`, "taken" across the package's files
  and for a bare import of a package named `flags`, the `--key` form's shape checks, toggle
  names as separate arguments) and steps 1 to 3; the session ended with step 4 uncommitted
  and step 5 not started. The reviewing model finished it (INT-040): step 4's import names
  come from `internal/load`, step 5 chooses the mains through the module's import graph,
  step 3 reads only each flag's description, and the card's test compares both forms on shop
  with the goldens. Score unchanged: 19 of 56. Committed `9de19e3`, `76afb4e`, `391b99e`,
  `50d6dbb`, `21458e9`, `d2a078d`, `34df13f` (step 4 as the agent left it), `1af5cf4`.
- 2026-12-09: S7e done (`docs/sessions/2026-12-09-S7e-1.md`). `apply` runs 6.5's steps 6 and 7
  in new file `apply_verify.go` (plus `warnf` in `cli.go`, and `tomlStringList` reading
  `verify.commands` in `apply_gen.go`): step 6 `go get`s the OpenFeature SDK (and the OFREP
  provider when configured) then `go mod tidy` (failure exits 1; the rollback comes in S8),
  step 7 runs `verify.commands` in order (the init template's three when none are set) and
  prints the exact `verified:` line, or `flagwire: warning: verification skipped` with
  `--no-verify` (first failure exits 3 with the 6.6 message plus the command's last 30 lines).
  `--no-commit` now exits 0; without it `apply` still stops before step 8's commit with
  `apply is not implemented yet`, exit 1. The offline unit tests keep steps 1–5 offline via
  the test-only `stopAfterStep5` hook. `apply/standard-manual-candidates` passes; score is
  20 of 56. Committed `27c1de7`.
- 2026-12-09: S7g done (`docs/sessions/2026-12-09-S7g-1.md`). The dirty check moved into
   `gitx.CheckApplyPreconditions` with the two D-054 fixes, each unit-tested; `apply` became
   idempotent (nothing changed: `nothing to apply: <keys> already gated`, no steps 6-8, no
   commit, exit 0); and `apply --json` prints the one `flagwire.apply/v1` document on stdout
   (site ids sorted by file then line, empty lists as `[]`), `note:` lines on stderr, with
   the generated paths, branch and short sha from steps 3-8 feeding the document.
   `apply/advanced-registrar-idempotent` passes; apply is 5 of 5; score is 24 of 56.
   Committed `66962f3`, `79c645f`, `9e1f956`, `c4f5509`.
- 2026-12-10: S8 done (`docs/sessions/2026-12-10-S8-1.md`). The D-055 fixes:
  `flagwire.toml` is read in a new `internal/config` package on
  `github.com/BurntSushi/toml` (9.2, pinned in `docs/LICENSES.md`) — `apply` (top keys
  and `verify`), `propose` (`[llm]`) and `scan` (`flags_package`) all use it, replacing
  the three line scans; an empty or blank `verify.commands` entry is refused before any
  change (exit 1, spec 5.1) instead of panicking, and an explicit `commands = []` skips
  verification with the `verification skipped` warning. And the rollback: on a step 6 or
  7 failure `apply` restores every backed-up file and deletes every file and directory it
  created (including go.mod and go.sum), prints `flagwire: verification failed:
  <command>` plus the command's last 30 lines to stderr, and exits 1 or 3 with no branch
  or commit (spec 6.6), leaving `git status --porcelain` clean outside `.flagwire/`.
  All three `apply-verify` tests pass; apply-verify is 3 of 3; score is 26 of 56.
  Committed `f4e183a`.
- 2026-12-10: S9a done (`docs/sessions/2026-12-10-S9a-1.md`). `internal/rewrite.AdoptFile`
  turns a boolean env read into a flag check with the old expression as its fallback
  (spec 6.7): shape A wraps the whole comparison containing the read in
  `flags.Enabled(C, flags.X, expr)`, shape B inserts `v = flags.Enabled(C, flags.X, v)`
  after the assignment or after the following `if err != nil` without else, `C` chosen
  as for jobs (`ctx`, `r.Context()`, else `context.Background()`), any other shape left
  alone and reported as a skipped read; the flags import (named as step 4) and
  `context` are added, edits spliced back to front, then gofmt (9.3). With it, the two
  Q17 apply fixes (D-056): the toggles error and note name `adopt --key <key> <NAME>`
  for one toggle and the names alone for several, and `--key ""` is refused by section
  8 (exit 2). No acceptance test of its own — the `adopt` command is S9b's; the unit
  tests (two goldens on the shop fixture, a table-driven shapes test) and `make check`
  pass. Score unchanged: 26 of 56. Committed `d6b7d0b`, `dcdb2dc`, `097a803`. The check
  (D-061): the `apply` fixes are right; the rewrite took one name per call, chose `C` from the
  function's parameters only and missed several of 6.7's cases, and the reviewing model
  reworked it (INT-053, `a941091`).
- 2026-12-11: S9b done (`docs/sessions/2026-12-11-S9b-1.md`). The two apply fixes first,
  each unit-tested: D-059 — a shared `verifyPrecheck` refuses an empty or blank
  `verify.commands` entry (exit 1) before any change, and `runCommand` errors on an empty
  command; D-060 — `apply` rolls back step 8's git changes when the commit fails
  (unstages, returns to the old branch, deletes the new one, exits 1 with git's error).
  Then `flagwire adopt` (`runAdopt` in `internal/cli/adopt.go`): `--all` in scan order, `--key` for one name,
  derived keys via `scan.ToggleKey`; `AdoptFile` runs over every file first to drop names
  with an unsupported read, then again with the kept names; reuses `apply`'s steps 3–8
  (`applyManifest` with `defaultValue` false, bootstrap, verify, commit on
  `flagwire/adopt-<keys>` with the 6.7 trailers), the same rollback and idempotence
  (`nothing to adopt: <kept> already adopted`, exit 0). `applyManifest` now takes the
  default value (apply true, adopt false). All three `adopt` tests pass; score is 29 of
  56 (tier 1: 29/31). Committed `3406383`, `9e245f4`, `7d22ce0`, `ed9f965`, `8f4259c`,
  `e43467a`. The check (D-062): `e43467a` read `.flagwire/scan.json` from an earlier run to
  pass the advanced script's last stanza, which was wrong; the stanza now goes back to the old
  code first (INT-060), `adopt` scans afresh (INT-059, `b9fccae`), and 6.7 says so, with Q21's
  answer (INT-061). The owner wrote to the agent twice at two hours (INT-057, INT-058).

- 2026-12-12: S10-1 (`docs/sessions/2026-12-12-S10-1.md`): the two carried fixes, each with a
  unit test. `scan` matches 6.3.3's vendor-SDK import paths exactly (`cadf74b`): an app's own
  `internal/openfeature` or `gopkg.in/launchdarkly/go-server-sdk.v5` no longer counts. A
  route-table entry counts only for the module's own struct types (`a86e1aa`), so
  `&http.Server{Addr: "/run/app.sock", Handler: mux}` is no longer a route. Then, 17 minutes in,
  the agent stopped on an instruction it imagined ("stop and wait for me"); `status` wasn't
  started. The check (D-063): both fixes are right; two older route-table gaps (pointer and alias
  element types) go to S12; the harness and `AGENTS.md` now say what ends a session (INT-063,
  INT-064); Q22 answered (INT-066). Score unchanged: 29 of 56.
- 2026-12-12: S10-2 done (`docs/sessions/2026-12-12-S10-2.md`). `flagwire status` (6.8): fresh
  scan + `flags.json` + config; reports every manifest flag (sorted by key) with its raw
  `defaultValue`, description, env name and its `flagwire`/`openfeature` uses (file, line, no
  func, sorted), then `unused` (manifest keys the code never checks) and `undeclared` (keys the
  code checks that the manifest lacks); plain lines `default on`/`off` for booleans and the
  value's JSON otherwise, `--json` for the `flagwire.status/v1` document, `--check` exits 1 on
  drift. Both `status` tests pass; tier 1 is 31 of 31; score is 31 of 56. Committed `cd0f6c2`.
  The check (D-064): it ended at step 9; `undeclared` also counts LaunchDarkly and Unleash keys, and
  an object default prints over several lines; both go to S17 (INT-067).
- 2026-12-13: tier 2 planned (D-066): ten cards with their reuse and traps, and Sprint 2's
  schedule. Q1, Q5 and Q23 to Q34 answered and written into the spec (D-065, INT-070); two
  locked scripts that couldn't pass were fixed (INT-068, INT-069). Score unchanged: 31 of 56.
- 2026-12-19: S16 done (`docs/sessions/2026-12-19-S16-1.md`). First Q20 (`93bea06`):
  `config.Load` returns `flagwire.toml: <message>` for parse and type errors, and every
  caller prints it as is, so a `flagwire.toml` that doesn't parse fails every command
  that reads it. Then `flagwire provider add ofrep` and `flagwire provider list`
  (`52eff0a`, `4d480aa`): `AddProvider` edits the raw TOML bytes (comments and key order
  kept); `provider add` checks the preconditions in order — already enabled (exit 0),
  the manifest's keys, git preconditions and `verifyPrecheck` — then backs up
  `flagwire.toml`, adds `ofrep`, regenerates the flags package (with `setup_ofrep.go`),
  records go.mod and go.sum, runs step 6 and verification, and commits on
  `flagwire/provider-ofrep` with subject `feat(flags): add the ofrep flag provider` and no
  Flags trailer; `provider list` prints the configured providers one per line.
  `provider/basic-add-ofrep` passes; score is 32 of 56 (tier 2: 1/25).
  Committed `93bea06`, `52eff0a`, `4d480aa`, `56c7253`.
  The check (D-068): it ended at step 9 and matches 7.6, `provider add`'s rollback included;
  `apply`, `adopt` and `status` still say `scan module: flagwire.toml: ...`, and `provider list`
  doesn't print `env` without a `providers` key; both go to S18 (INT-072). S17's "Done when" names
  its unit tests (INT-073).
- 2026-12-21: S17 done (`docs/sessions/2026-12-21-S17-1.md`). First the two status defect
  fixes (D-064), each with a unit test: `statusUses` counts only `flagwire`/`openfeature`
  uses (`3a35d5d`), and `defaultText` prints object defaults on one line (`49d6a18`). Then
  `internal/flagd` (`6778975`) and the `flagd` field in `status` (`3f94158`), non-boolean
  manifest flags skipped with a warning instead of an error (`e33f676`, spec 788),
  `flagwire sync flagd` (`83fb7ae`) — boolean flags only, existing entries and top-level
  keys kept as-is, stale flags removed, `$schema` always, one line per flag in key order,
  `wrote <path>` or `would ...` with `--dry-run` — and `flagwire toggle` (`770b426`): value,
  file then key checks in that order, changes only `defaultVariant` by in-place
  `os.WriteFile` (same inode), and `--k8s-configmap NAME` pipes `kubectl create configmap
  ... --dry-run=client -o yaml` into `kubectl apply -f -`. All four `flagd` tests pass and
  both `status` tests still pass; score is 36 of 56 (tier 2: 5/25).
  The check (D-069): it ended at step 9 in 87 minutes and matches 7.7 and 6.8; JSON `null` in the
  flagd file makes `sync` and `toggle` panic, and the file's encoding escapes `<`, `>` and `&` in
  kept targeting; both go to S19 (INT-074). S18's first unit tests take the scripts' own inputs
  (INT-075). Q35 is open.
- 2026-12-22: S18 done (`docs/sessions/2026-12-22-S18-1.md`). First the two carried
  defects from S16 (D-068), each with a unit test: `freshScan`/`adoptScan` return
  `flagwire.toml`'s error as is (`576151f`), and `env` is always a provider — `provider list`
  prints `env` first then the configured ones in file order, and `AddProvider` puts `env`
  first in an array that lacks it (`78e133a`). Then `flagwire deploy snippet compose|k8s`
  (`676372a`): `ComposeSnippet`/`K8sSnippet` in `internal/flagd/snippet.go` (templates
  built from the golden files), the command in `internal/cli/deploy.go` (needs `init`,
  resolves `--app`/`--image`/`--file` like `toggle`; the k8s form reads the flagd file and
  exits 1 on the missing file before printing anything); `TestComposeSnippet` and
  `TestK8sSnippet` compare byte-for-byte against the goldens, the k8s test taking the
  script's own inputs (the flagd file as-is, final newline included, `--app glas`). Both
  `deploy` tests pass; score is 38 of 56 (tier 2: 7/25).
  The check (D-070): 36 minutes, step 9, no intervention, and it matches 7.8 and 5.1. The whole
  suite now also runs at the review (38 of 56 there too), and both `e2e-glas` scripts pass on this
  code. `deploy.go` has no unit test, and an absolute `--file` lands under the module (S17's code,
  and the card's advice); both go to S19 (INT-076). Q35 and Q36 are answered.
- 2026-12-22: S19 done (`docs/sessions/2026-12-22-S19-1.md`). The three defects carried by
  D-069 and D-070, each with unit tests: a file that is not a flagd file (top level, `flags`
  or a flag entry not a JSON object, `null` included) now fails `sync` and `toggle` before
  any change with exit 1 and `flagwire: <file>: <what is wrong>` wrapping `flagd.ErrBadFile`
  (`60e0a4e`); the file encoding no longer HTML-escapes kept targeting and `$evaluators` —
  one `json.Encoder` with `SetEscapeHTML(false)` writes the flags map, the toggled entry and
  the whole file (`4836515`); and an absolute `--file`/`flagd_file` is used as it is while a
  relative one stays under the module, via `flagdPath` in `sync`, `toggle`, `deploy` and
  `status`, the Compose volume printing an absolute source without `./` (`3bbfbcf`).
  Both `e2e-glas` scripts pass and `deploy` got its first unit tests (`TestRunDeploy`);
  score is 40 of 56 (tier 2: 9/25).
  The check (D-071): 66 minutes, step 9, no intervention, and it matches 7.7 and 7.8 but for one
  message: `sync flagd` doesn't name a file whose JSON is broken. `deploy.go`'s `splitArgs` repeats
  `splitFlags`; both go to S15 (INT-078). A `make score-update` without `FLAGWIRE_GLAS_DIR` shows 38
  with two skipped; the `Makefile` now finds the checkout itself (INT-081). Q37 is answered.
- 2026-12-23: S15 done (`docs/sessions/2026-12-23-S15-1.md`). First the two defects carried by
  D-071, each with unit tests: `sync flagd`'s `ErrBadFile` errors name the file and its entries
  are checked in sorted key order (`45c83cc`), and `deploy.go`'s `splitArgs` is gone — `runDeploy`
  reads the positional flags and `captureDeploy` calls `splitFlags` (`c10aef3`). Then `flagwire pr`
  (spec 7.5), no network: a fake GitHub (`fakegithub`) and a local bare remote. Token from
  `FLAGWIRE_GITHUB_TOKEN` or file credentials (`0d57b44`); preconditions in order — logged in,
  on a `flagwire/` branch, clean tree (`7c705b7`); repo from the remote's fetch URL in the two
  GitHub shapes, `--repo` override, user:pass never printed; base from `--base` or the repo's
  default branch (`9fe047c`, `b493135`); commit range `<remote>/<base>..HEAD`, falling back to
  `<base>..HEAD` then `HEAD`, flagwire commits by their `Generated-by:` and `Flags:` trailers, the
  newest one's subject as title, the body from the union of flags minus keys `flags.json` lacks,
  sites from a fresh scan, refusal before push when there are none (`4095281`); `git push -u` then
  `POST /pulls` with `draft` always in the JSON, printing only `opened <html_url>`
  (`6fef2fe`). All three `pr` tests pass; score is 43 of 56 (tier 2: 12/25).
  The check (D-072): 138 minutes, step 9, no intervention, and it matches 7.5 but for two misses: a
  failed GET for the default branch goes on with `main`, and a remote's URL that doesn't parse is
  printed with its password; both go to S14 (INT-082), and Q38 is answered. Two older defects its probes
  found go to S13 and S11b (INT-083). After a checkpoint the card may be read again (INT-085).
- 2026-12-26: S14 done (`docs/sessions/2026-12-26-S14-1.md`). First the two D-072 defects in `pr`,
  each with a unit test: a failed GET for the default branch now fails instead of going on with
  `main`, and a remote's URL is split at its last `@` so a password in the user is never printed
  (`b83c165`); then `TestRunPR` against a fake GitHub and the flagwire-commits leave-outs
  (`ef6b024`). Then `flagwire auth` (spec 7.4): credential storage in a file or the OS keychain —
  `Cred` with Load/Save/Delete and the Token error, go-keyring (`96bb759`); `github.User` with
  `ErrUnauthorized` for 401 (`1374b18`); `auth login --token-stdin`, `status` and `logout` with the
  card's default client id (`ede47d3`); `login --with-gh` taking the token from `gh auth token`
  without a shell (`e5518e9`); and the OAuth device flow — request the device code, print the
  one-time code and the verification URL, poll with the pending/slow_down/expired rules, the env
  token first (`6c18dd7`). All three `auth` tests pass; score is 46 of 56 (tier 2: 15/25).
  The check (D-073): 169 minutes, step 9, no intervention, and it matches 7.4 but for two small misses
  (JSON without a token, `logout` without a config directory). One unit test read the machine's
  keychain and one wrote to its config folder, so CI was red; the reviewing model fixed them all
  (INT-087, `c4ff286` and `0bcaff5`). Q39 is answered. Every checkpoint carries the slice's card from
  now on (INT-088).
- 2026-12-30: S13 done (`docs/sessions/2026-12-30-S13-1.md`). First the D-072 defect with its own
  commit: the six commands that take no arguments (`init`, `scan`, `propose`, `status`, `pr` and
  `version`) refuse an extra argument with exit 2 (`85d6c81`). Then `flagwire propose` asks the
  configured model: `Chat` for the chat completions API in `internal/llm/chat.go` (`55c0a63`);
  `StripFence` and `Validate` with the seven exact problem lines in
  `internal/propose/validate.go` (`c91c4bb`); the embedded prompt, the strict JSON schema and
  `Ask` with at most three requests, a retry that resends the conversation, and a 5-minute
  timeout per request in `internal/propose/model.go` (`6ce7f5a`); and `runPropose` moved to
  `internal/cli/propose.go`, asking the model between scan and output — a partial `[llm]`
  config fails before the scan with 7.3's two messages, an unreachable model fails with 7.3's
  message and leaves `proposals.json` as it was, three invalid answers fall back to the
  heuristic with its warning, and `--no-llm` sends nothing (`ba0c687`). All three `propose-llm`
  tests and the three `propose` tier 1 tests pass; score is 49 of 56 (tier 2: 18/25).
  The check (D-074): 105 minutes, step 9, no intervention, and it matches 7.3. The reviewing model fixed
  four small leftovers (INT-091): a password in the base URL and a repeated key in the error, LM Studio's
  error texts, and tests for what is sent. A rollback gap in `apply` and `adopt` goes to S11b (INT-093).
  U10 with LM Studio (D-075): two of three first answers valid, all three after one retry; the owner found
  the output hard to read (2.5 of 5), so S11a lists what a feature holds and S20 gives a terminal look.
- 2026-12-30: S11a done (`docs/sessions/2026-12-30-S11a-1.md`). `scan` reports `go` statements as
  job candidates (7.1): a named job's `target` is `<pkg>.<Func>` or `<pkg>.<Type>.<Method>` from
  the `*types.Func` and its receiver without the `*` (an embedded or interface method takes the
  interface's name), anything else — a builtin or a variable — is `types.ExprString` of the
  callee; an anonymous function literal is numbered per file in source order of its `go`
  statements only, and a target already seen gets `#2` in file, line order over the module.
  `Candidate` gains `Target` and `Anonymous` and a `MarshalJSON` that writes the job's shape
  (`id`, `kind`, `target`, `anonymous`, `file`, `line`, `func`). The heuristic makes each named
  job its own feature, keyed by the `Slug` of the target's last part (6.4 rule 2); the model gets
  the named jobs too, anonymous ones left out of the sent doc (7.3); and plain `propose` lists
  what each feature holds — `Routes under /S (N routes)`, `Background job <target>` or `N
  background jobs`, `Existing toggle NAME` — joined by `;`, with the `next:` line (6.4 rule 5,
  D-075). All three `scan-jobs` tests pass; score is 52 of 56 (tier 2: 21/25). Committed
  `a33a5c6`, `5df45e4`, `38477d9`, `15af683`, `5036ad9`.
  The check (D-076): 96 minutes, step 9, no intervention, and it matches 7.1, 6.4 and 7.3 but for rare
  callees. (A promoted method has its own type's name, and literals are numbered for each function name in a
  file.) The reviewing model fixed three things (INT-096): `go err.Error()` crashed `scan`, several type
  arguments stayed in the target, and `#2` followed the import graph instead of the files' order, for routes
  since S3 (`5129581`, `50b1134`). S11b's card has code blocks for its tests' inputs (INT-097).
- 2026-12-31: S11b done (`docs/sessions/2026-12-31-S11b-1.md`). First the two small defects of
  older slices, a commit each (D-072, D-074): `gitx.dirtyTree` runs `git status --porcelain
  --untracked-files=normal` and reads stdout alone, so git's warnings no longer make a clean tree
  dirty, and the error on git failure is `check working tree: ` plus stderr (`99bd371`,
  `TestCleanTreeWithWarning`); and a failure in `apply`'s or `adopt`'s steps 2 to 5 rolls back —
  each `failf` from `applyManifest`'s to the `go.mod`/`go.sum` backup now calls `rollback`
  (`fccceaf`, `TestEarlyFailureRollsBack`). Then `apply` gates a job: `gateJob` in
  `internal/rewrite` wraps the `go` statement's two ends in `if flags.Enabled(C, flags.K, true)
  {` and `}` (two insertions at the statement's offsets, gofmt indents the rest), the context
  chosen by the shared `contextAt` — `ctx`, else `r.Context()`, else `context.Background()` —
  and a statement already gated for the same key in the `if`'s own body is left alone
  (`d43b3f3`, `TestGateJobCleanup`, `TestGateJobNested`, `TestGateJobAgain`); `applyGate` splits
  its sites into routes and jobs and prints `gated <key>: 1 route, 2 jobs`, each job's row
  showing its target (6.5 Output, 7.1) (`108e4f9`, `TestApplyJobs`). Both `apply-jobs` scripts and
  the tier 1 apply/apply-verify/adopt scripts pass; score is 54 of 56 (tier 2: 23/25).
  The check (D-077): 108 minutes, step 9, no intervention, and it matches 6.5 and 7.1. The reviewing model
  fixed two leftovers (INT-100): a route or a job gated for two keys was gated again when the first was applied
  again, for routes since S7, and a rollback said `rollback failed` for a file that hadn't changed (`a57e8e3`,
  `336da6d`). Three cases of `TestGateJobAgain` couldn't fail, and can now. S20's card has the owner's signs
  (INT-101).

## Next

The rest of tier 2, in `docs/PLAN.md`'s order: S20 the terminal look, S12 routers.

## Schedule (the reviewing model keeps this section)

S11b was done on Thu 31 Dec, before noon. S20 is next, that afternoon or Fri 1 Jan; then S12 Sat 2 Jan, which
leaves Sun 3 Jan, when tier 2 ends, as the one buffer day (D-075). Tier 2 is at 23 of 25, past the 20 that G2
needs: from here a slip cuts S12.

## Blocked

Nothing.

## Questions

The coding agent writes here when a test or the spec looks wrong or unclear: which test, which
spec section, and why.

None yet.
