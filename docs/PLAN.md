# Plan

Locked (`tests/LOCKED`). The coding agent reads this; the owner or the reviewing model changes it,
as a logged intervention. Dates are the course's (Agentic Computer Science, UL FRI 2026/27).

## How the work is cut

- A **slice** is one piece of work with its own acceptance tests. A slice may take several
  sessions; a session works on one slice only and starts fresh (no carried-over chat).
- Tests are grouped by **feature** (`tests/scripts/<feature>/`) and **level** (basic, standard,
  advanced). A slice card names the features it must make pass. Inside a slice: basic first.
- A slice is **done** when its tests pass and `make check` passes. The ratchet then keeps them
  passing.
- A tier starts when the tier before it is done, or when the owner decides to move on (a logged
  decision, with the failing tests named).
- Size: each commit stays under about 300 changed lines; a slice that needs more is split across
  sessions, never squeezed into one giant commit.

## Starting a session

The owner opens a new OpenCode session in the repository and sends exactly this, with the slice
filled in, so every session starts the same way and the experiment compares like with like:

```
Work on slice S2 from docs/PLAN.md. Follow AGENTS.md.
```

Anything else the owner types during a session is an intervention and goes in
`docs/INTERVENTIONS.md`.

## Schedule

| When | What |
|---|---|
| Mon 9 Nov to Sun 15 Nov | Setup (owner): LM Studio, Tailscale, OpenCode, pins in `docs/STACK.md`. Smoke session on S0. Pitch slide uploaded before the lecture |
| Mon 16 Nov | Pitch (3 minutes, one slide) |
| Wed 18 Nov | Written proposal |
| 16 Nov to Sun 13 Dec | **Sprint 1: tier 1**, S0 to S10. Milestone self-submitted on Moodle by Sun 13 Dec: the score table, the interventions so far, one finding |
| Mon 14 Dec | Checkpoint: 3-minute lightning talk and the written sprint deliverable |
| 14 Dec to Sun 3 Jan | **Sprint 2: tier 2**, in the priority order below, dated in "Sprint 2 schedule". Sprint review Mon 21 Dec |
| Mon 4 Jan | Exam (not about the project) |
| 5 to 10 Jan | Glas demo, report, freeze. No new features after Thu 7 Jan |
| Mon 11 Jan | Demo Day (10 minutes); report and code due |

Targets for each week of Sprint 1: S0 to S2 by Sun 22 Nov; S3 to S5 by Sun 29 Nov; S6 to S8 by
Sun 6 Dec; S9, S10 and catch-up by Sun 13 Dec.

**Tier 2 priority** (the demo needs the first four): S16 provider, S17 flagd, S18 deploy, S19
Glas; then S15 pr and S14 auth; then S13 propose-llm; then S11 jobs (S11a scan, S11b apply) and
S12 routers. If time runs short, cut from the end of this list. S20, the terminal look, comes before S12
(D-075).

### Sprint 2 schedule

Ten cards, one session a day at most, each reviewed before the next starts, as in tier 1 (D-066).
A session that hits the stop rule commits what it has, and the same card's second session takes
the next free day; the buffer days absorb it.

| Date | Session (card) | The owner, outside the sessions | Score if on time |
|---|---|---|---|
| Mon 14 Dec | S16 provider, after the lecture | checkpoint talk; Q4's client id when it is ready | 32 |
| Tue 15 Dec | S17 flagd | | 36 |
| Wed 16 Dec | S17's second session if it stopped, else free | UX run 1 of U1 to U9 (tier 1) | |
| Thu 17 Dec | S18 deploy | | 38 |
| Fri 18 Dec | S19 Glas, with `FLAGWIRE_GLAS_DIR` | | 40 |
| Sat 19 and Sun 20 Dec | buffer for S16 to S19 | UX run 1 of U13 and U15 with Docker: the demo, timed | |
| **Mon 21 Dec** | **sprint review** | show U15 live: scan, apply admin, provider add ofrep, sync flagd, toggle admin off and on with Glas running, status | **40 of 56** (tier 2: 9 of 25) |
| Tue 22 Dec | S15 pr | | 43 |
| Wed 23 Dec | S14 auth | U11 and U12 once Q4's app exists | 46 |
| Thu 24 to Sat 26 Dec | no sessions | | |
| Sun 27 Dec | S13 propose with a model | U10 with LM Studio | 49 |
| Mon 28 Dec | S11a scan jobs | | 52 |
| Tue 29 Dec | S11b apply jobs | | 54 |
| Wed 30 Dec | S12 routers | | 56 |
| Thu 31 Dec to Sun 3 Jan | buffer; tier 2 ends Sun 3 Jan | report draft: Method and Results from Sprint 1 | |
| Mon 4 Jan | exam | | |
| Tue 5 to Thu 7 Jan | fixes only; no new features after Thu 7 Jan | UX run 2 of U1 to U15; the report | |
| Fri 8 to Sun 10 Jan | freeze | the report, the demo's timing | |
| Mon 11 Jan | Demo Day | report and code due | |

**Done by the review on Mon 21 Dec:** S16 to S19, the demo path: the OFREP provider, flagd and
`toggle`, the deploy snippets and Glas end to end, so U15 runs live (G3, G4). If that slips, the
buffer days go to it first, and S15 waits.

**What is cut first,** from the end of the priority list: S12 routers (2 tests), then S11b
apply-jobs (2), then S11a scan-jobs (3), then S13 (3). G2 needs 20 of 25: cutting S12 and S11b
still leaves 21, so S11a is the last card G2 can do without. A card not started by Sun 3 Jan is
cut, not squeezed into the week of the exam. If S11b is cut after S11a is done, `apply` still has to
refuse a job before any change: that is then a fix of its own (D-074).

## Tier 1 slices

### S0 Skeleton and CLI
- **Goal:** `src/go.mod`, `cmd/flagwire`, command dispatch, `version`, `help`, exit codes,
  `--dir`, the `flagwire: ` error format.
- **Spec:** 4, 6.1, 9.1.
- **Tests:** `cli` (3).
- **Notes:** dispatch with the standard `flag` package, one `FlagSet` per command. Flags may come
  after arguments (spec 4): parse, take the first argument, parse the rest again. `help` lists
  only commands that exist in this build. Go version: `go 1.27.0` in `src/go.mod`.

### S1 init
- **Goal:** `init`: `flagwire.toml`, `flags.json`, `.gitignore`, checks before writing.
- **Spec:** 5.1 to 5.3, 6.2.
- **Tests:** `init` (3).
- **Notes:** write the TOML from a fixed template, not a library. The manifest is written with
  two-space indentation and sorted keys (`encoding/json` with `MarshalIndent` sorts map keys).

### S2 Loading and environment toggles
- **Goal:** load the module's packages with type information, fall back to syntax when it doesn't
  type-check; find `os.Getenv`, `os.LookupEnv`, lookup-function reads and `flag.Bool` toggles;
  `scan --json` and the plain listing.
- **Spec:** 6.3 (intro), 6.3.1, 6.3.4.
- **Tests:** `scan-env` (3).
- **Notes:** `golang.org/x/tools/go/packages` with `NeedSyntax|NeedTypes|NeedTypesInfo|NeedFiles|NeedName`,
  `-mod=readonly`. Count packages with errors for the warning. Keep the JSON types in one file;
  every list is present even when empty.

### S3 Route candidates
- **Goal:** `ServeMux` and `http.Handle*` registrations, registrars, route tables.
- **Spec:** 6.3.2.
- **Tests:** `scan-routes` (3).
- **Notes:** registrars and route tables need type information. `line` for a table entry is its
  opening brace. Duplicate patterns get `#2`.

### S4 Flags in use
- **Goal:** OpenFeature, LaunchDarkly, Unleash and flagwire's own flag checks, from syntax.
- **Spec:** 6.3.3, 6.3.4.
- **Tests:** `scan-flags` (3).
- **Notes:** no type information here: match imports by path and resolve constant keys by reading
  `const` declarations.

### S5 propose (heuristic)
- **Goal:** features from routes and boolean toggles; `.flagwire/proposals.json`.
- **Spec:** 6.4.
- **Tests:** `propose` (3).
- **Notes:** the slug rules (camelCase, runs of other characters) are easy to get subtly wrong;
  unit-test them.

### S6 The flags package
- **Goal:** generate `flags.go` and `setup.go` (and later `setup_ofrep.go`) from the manifest.
- **Spec:** 8.
- **Tests:** none of its own; `apply/basic-shop-admin` compares the result with
  `tests/golden/flags/`. Write unit tests that render the golden cases.
- **Notes:** embed the templates (`embed`, `text/template`), then `go/format`. There is no
  `make test T=...` for this slice, and the `apply` scripts fail until S7: in `AGENTS.md`'s steps,
  "the test" is a unit test in `src/` that renders one golden case (manifest in, `flags.go` and
  `setup.go` out) and compares it with `tests/golden/flags/<case>/` after `gofmt`. Start with
  `admin`, then the cases with two keys, then `setup_ofrep.go`. The slice is done when those unit
  tests and `make check` pass.

### S7 apply, split after S7-1
S7 was one slice for all of 6.5. Its first session (2026-12-07-S7-1) committed the four items it
carried: `91152a8` (S4's scan fix), `0dd6ee6` (S5's plain `propose`), `6161c71` (empty keys left
out) and `79131bc` (section 8's key check and line breaks in descriptions). Then it went round in
circles on `apply` itself: one 984-line file, designed in its reasoning, written once, never built,
and started again at every checkpoint. 6.5 doesn't fit in one stretch of the model's context
(D-047). `apply` is now seven slices, S7a to S7g, each with its own test and small enough for one
session (the old S7d was split in two after S7c, D-052). In each, keep the files under about 300 lines (`AGENTS.md`, "Your context is small") and
put code where spec 9.1 says.

### S7a apply: preconditions
- **Goal:** `apply`'s two argument forms and its preconditions, in 6.5's order, with their exit
  codes and messages, checked before any change. When every precondition passes, `apply` still
  stops with `flagwire: apply is not implemented yet` and exit 1, as now; S7d goes on from there.
- **Spec:** 6.5 (the synopsis and "Preconditions"), 6.4 rule 5 (the description for `--key`),
  section 8 (the key check).
- **Tests:** `apply/advanced-preconditions`.
- **Notes:** no network. The key check is `79131bc`'s, in `internal/gen`. "The manifest as apply
  will leave it" is `flags.json`'s keys plus the new ones: read `flags.json` in
  `internal/manifest`, which S7d will also write. The dirty check leaves out `.flagwire/`.

### S7b apply: gating sites
- **Goal:** `internal/rewrite` gates the sites in one Go file: it wraps each candidate's handler as
  6.5's table says (`flags.Gate` for an `http.Handler`, `flags.GateFunc` for a function, route-table
  entries included) by splicing at node positions, back to front; adds the flags package's import,
  named `flags`, or `featureflags` when that name is taken; and runs gofmt on the file (9.3). A site
  already wrapped for the same key is left alone. Not called by `apply` yet.
- **Spec:** 6.5 ("Site rewrites", step 4, the first sentence of "Idempotence"), 8.1 (the constant
  names), 9.3.
- **Tests:** none of its own. "The test" in `AGENTS.md`'s steps is a unit test in
  `src/internal/rewrite` that gates a fixture's file and compares it with the golden file after
  gofmt and after merging the imports into one sorted block, as `cmpgo` does (`tests/README.md`):
  first `shop`'s `internal/web/routes.go` for `admin` (`tests/golden/shop-admin/`), then for
  `catalog` (`shop-catalog`), then `lectures`' `internal/admin/admin.go` for `admin` and `reports`
  (`lectures-admin-reports`, route tables). The candidates come from `scan` on the fixture, as
  `apply` will get them.
- **Notes:** 9.1's files: `splice.go` (edits at byte offsets, back to front), `gate.go`,
  `imports.go`. Never print a whole rewritten tree. Each site needs its handler expression's
  byte offsets in its file and whether the site takes an `http.Handler` or a function. `scan`
  has both when it finds the candidate (`candidateFor` gets the handler's `ast.Expr`; registrars
  and tables check the parameter's or field's type): keep them on `scan.Candidate` in fields left
  out of the JSON (`json:"-"`), so `scan.json` stays as it is. Choose `Gate` or `GateFunc` by
  that type, as 6.5's table says, not by `Via`: every golden site that isn't a `HandleFunc` takes
  an `http.Handler`, so a unit test of your own covers a registrar parameter or a table field of
  a function type (`GateFunc`).

### S7c apply: `flags.Setup()` in main
- **Goal:** `internal/rewrite/bootstrap.go` adds `flags.Setup()` as the first statement of
  `func main()`, with the import, in every `main` package that has a gated site or imports a
  package with one, directly or through other packages of the module, unless it already calls it.
  Sites in package `main` itself (`lectures`' wrapper registrar) are gated as in S7b.
- **Spec:** 6.5 (steps 4 and 5), 9.3.
- **Tests:** none of its own; "the test" is a unit test in `src/internal/rewrite` against
  `tests/golden/shop-admin/cmd/shop/main.go`, `lectures-admin-reports/cmd/lectures/main.go` and
  `lectures-login/cmd/lectures/main.go`, compared as in S7b.
- **Notes:** the module's import graph comes from `internal/load`. First, S7b left three things in
  `internal/rewrite`; fix each with a unit test and commit before `bootstrap.go`. (1) `GateFile`
  takes one key, and S7b's test rescans between keys; `apply admin reports` can't: until step 6's
  `go get` the generated package doesn't type-check, and an untyped file loses its route tables.
  Let it take each site with its key and edit the original bytes in one pass (9.3), so the lectures
  test calls it once, without the rescan or the stub. (2) Step 4's "taken in the file" covers any
  `flags` the spliced code would meet, not only an import: with a local `flags` at a site, or a
  package-level `flags` in the package, S7b's output doesn't compile. (3) The generated package is
  always `package flags`: the import is bare only under the name `flags`, and a bare import of the
  flags path already there is named `flags`, whatever the path's last element.

### S7d apply: steps 1 to 5
- **Goal:** after the preconditions, `apply` runs 6.5's steps 1 to 5, each in a file of its own
  beside `apply.go`: back up every file it will change and remember those it creates; add the keys
  to `flags.json`; regenerate the flags package (`internal/gen`); gate each file's sites, all its
  keys in one `rewrite.GateFile` call; and add `flags.Setup()` to each `main` that needs it
  (`rewrite.BootstrapMain`). Both forms take the sites from one fresh scan (`proposals.json` holds
  ids, not offsets). Past step 5 `apply` still stops with `apply is not implemented yet`, exit 1.
- **Spec:** 6.5 (steps 1 to 5), 5.2 (`flags.json`), 6.4 rule 5 (the `--key` form's description).
- **Tests:** none of its own; "the test" is a unit test in `src/internal/cli` that runs `apply
  --no-commit` outside git on copies of `shop` after `init`, as `apply admin` after `propose
  --no-llm` and as the `--key catalog` form of `apply/standard-manual-candidates`, and compares
  the files with `tests/golden/shop-admin`, `shop-catalog` and `flags/` as S7b did, and
  `flags.json` as that script does.
- **Notes:** no network. `internal/manifest` writes `flags.json` with sorted keys, two-space indent
  and a final newline. First, each with a unit test and committed before `apply.go` grows:
  (1) S7c's card also asked for the choice of mains, which it left out: a `main` package gets
  `flags.Setup()` when it has a gated site or imports, directly or through the module's packages,
  one that has; the graph comes from `internal/load`'s files. (2) "Taken" still misses two cases,
  each giving code that doesn't compile: a package-level `flags` in another file of the package
  (a CLI's `var flags`), and a bare import of a package named `flags` whose path ends otherwise
  (`github.com/jessevdk/go-flags`); `internal/load` knows both, so the rewrite can get them from
  its caller. (3) S7a's defects here: the `--key` form's key isn't looked up among the proposals,
  so the toggles-only error and the `note:` line are the first form's only (now `apply --key
  recommendations --candidate 'route:GET /products'` on `shop` is refused); `internal/manifest`
  keeps each flag as raw JSON, so a flag apply didn't create, of any `flagType` and with any other
  fields, stays as it is (5.2) instead of making `apply` exit 1; and the toggle names in that note
  and error are separate arguments, as `adopt` takes them: spaces, not `, `.

### S7e apply without a commit
- **Goal:** `apply` runs 6.5's steps 6 and 7 (`go get` and `go mod tidy`, then verification) and
  prints the output lines, the `note:` lines included; `--no-commit` stops there; without it
  `apply` still ends before committing, until S7f.
- **Spec:** 6.5 (steps 6 and 7, "Output"), 6.6 (the commands and the `verified:` line; a failing
  command and the rollback are S8's).
- **Tests:** `apply/standard-manual-candidates`.
- **Notes:** needs the network (`go get`). S7d already prints the `gated`, `generated` and
  `added flags.Setup()` lines, or step 5's note, in 6.5's order, and then stops with `apply is not
  implemented yet`; S7e runs steps 6 and 7 where that stop is and prints `verified:` (or the
  `--no-verify` warning) after S7d's lines. S7d's unit tests (`src/internal/cli`,
  `apply_gate_test.go` and `apply_bootstrap_test.go`) expect that stop and run offline: keep them
  offline, for example with a variable only tests set that stops `apply` after step 5, rather
  than letting them run `go get`.

### S7f apply's commit
- **Goal:** without `--no-commit`, `apply` commits on a branch: the current one if it starts with
  `flagwire/`, else `flagwire/<keys>` with `-2`, `-3` appended when that is taken; it stages only
  the files it changed or created, writes 6.5's message and trailers, and prints the
  `committed on branch` line.
- **Spec:** 6.5 ("Commit", "Output").
- **Tests:** `apply/basic-shop-admin`, then `apply/standard-route-tables`.
- **Notes:** git through the `git` command, in `internal/gitx` (9.1): the branch, staging and
  the commit. S7a's dirty check stays where it is until S7g, which moves it into `internal/gitx`
  with its two fixes (D-054).

### S7g apply: idempotence, `--json` and the dirty check
- **Goal:** `apply` on what is already gated changes nothing, prints
  `nothing to apply: <keys> already gated`, commits nothing and exits 0; `--json` prints 6.5's
  document; S7a's dirty check moves into `internal/gitx` with two fixes.
- **Spec:** 6.5 ("Idempotence", the `--json` shape, the preconditions on a clean tree).
- **Tests:** `apply/advanced-registrar-idempotent`.
- **Notes:** the two fixes, each with a unit test, before the rest: untracked files count
  whatever the user's git config says (`git status --porcelain --untracked-files=normal`; with
  `status.showUntrackedFiles=no` S7a's check sees none), and outside a git repository `apply`
  needs `--no-commit` even with `--allow-dirty` (S7a's check skips that rule too). Under `--json`,
  `note:` lines go to stderr (section 4, Q17).

### S8 Verification and rollback
- **Goal:** run `verify.commands`; on failure restore every file, remove created ones, exit 3.
- **Spec:** 6.6.
- **Tests:** `apply-verify` (3).
- **Notes:** back up before the first write; restore `go.mod` and `go.sum` too. A failure in 6.5
  step 6 (`go get`, `go mod tidy`) rolls back the same way and exits 1. Two defects from S7e, each
  with a unit test, before the rest (D-055): `flagwire.toml` is read in `internal/config` (9.1)
  with `github.com/BurntSushi/toml` (9.2; record it in `docs/LICENSES.md` first), and `apply`,
  `propose` (`[llm]`) and `scan` (`flags_package`) all read it there, instead of three line scans.
  `apply`'s scan ignores a multi-line array, a comment after the value, `key=value` without spaces
  and single-quoted strings, and drops a command with a comma in it (`go vet -tags=a,b ./...`), so
  it runs the template's commands, or fewer, and says nothing. Second, an empty or blank entry in
  `verify.commands` is refused as 5.1 says, instead of a panic. Beyond the fixes, 5.1 now says what
  an explicit `commands = []` does (no verification, with the warning; Q18). Unit tests of the
  rollback stay offline: test the restore on a backup directly, as S7f tested `applyStep8`, not
  through `runApply`, whose step 6 runs `go get` (D-058).

### S9a adopt's rewrites
- **Goal:** `internal/rewrite` turns a boolean env read into a flag check with the old expression
  as its fallback (6.7's shapes A and B), with the context 6.5 chooses for jobs, and reports any
  other shape; the `adopt` command is S9b's.
- **Spec:** 6.7 ("Shapes"), 6.5 (the context `C`, after the site table); 6.5's preconditions and
  section 8 for the fixes below.
- **Tests:** none of its own, as in S7b. "The test" in `AGENTS.md`'s steps is a unit test in
  `src/internal/rewrite` that rewrites a fixture's file and compares it with the golden file as
  `cmpgo` does (`internal/rewrite`'s tests already have that comparison): first `shop`'s
  `internal/config/config.go` for `FEATURE_RECOMMENDATIONS` under `recommendations` (shape A,
  `tests/golden/shop-recommendations/`), then for `SHOP_BETA_CHECKOUT` under `beta-checkout`
  (shape B after the `if err != nil`, `tests/golden/shop-beta-checkout/`), the reads coming from
  `scan` on the fixture, as `adopt` will get them. Then a table-driven test for what the goldens
  lack: `r.Context()` from a `*http.Request` parameter `r`, `ctx` from a `context.Context`
  parameter, shape A with `!=`, shape B with no `if err` after it, and an unsupported read
  (`if v := os.Getenv("X"); v == "1"`) reported and left alone.
- **Notes:** two fixes to `apply` from Q17, each with a unit test, before the rest (D-056): the
  toggles error and note name `adopt --key <key> <NAME>` for one toggle and the names alone for
  several (S7a's code puts `--key` before every name, which 6.7 refuses); and `--key ""` is refused
  by section 8's rule (exit 2) instead of counting as no `--key`. Then the rewrite, beside
  `GateFile`: it takes the file's bytes, the toggle's name, the key, and the lines of its reads (a
  `scan.Read` carries file and line only), finds each read's `os.Getenv`/`os.LookupEnv` call with
  that name on its line, and splices by byte offset, back to front, then gofmt (9.3), adding the
  flags import as step 4 names it and `context` when `C` is `context.Background()`. The flag is
  named by its generated constant (8.1). One function per shape, built and tested before the
  next.

### S9b adopt
- **Goal:** `flagwire adopt` turns the named boolean env toggles, or `--all`, into flags with the
  old expression as their fallback, through S9a's rewrites and `apply`'s steps.
- **Spec:** 6.7; 5.1 (`verify.commands` for `adopt`); 6.5 ("Commit") and 6.6 for the fixes below.
- **Tests:** `adopt` (3).
- **Notes:** two fixes to `apply` from S8's check, each with a unit test, before the rest (D-059,
  D-060). First, 5.1's refusal of an empty or blank `verify.commands` entry goes in one function
  that `apply` and `adopt` both call before any change, tested through `runApply` (offline: the
  refusal comes before step 1; S8 tested only `EmptyVerifyEntry`, so removing the refusal from
  `runApply` failed no test), and `runCommand` returns an error for an empty command instead of
  indexing nothing. Second, Q19: when step 8 fails (the branch, `git add` or `git commit`),
  `apply` rolls back through `rollback()`, unstages its files, switches back to the branch it
  started on and deletes the branch it created, then exits 1 with git's error. Test it offline on
  a temporary repository whose pre-commit hook fails, calling the commit step and the rollback
  directly as S7f tested `applyStep8`, not through `runApply` (whose step 6 runs `go get`). Then
  `adopt` reuses `apply`'s backup, steps 3 and 5 to 8 and `rollback()`; its own parts are the key
  (`--key` for one name, else 6.4 rule 3), the manifest entry (`defaultValue` false,
  `Adopted from NAME`), the branch `flagwire/adopt-<keys>`, the subject, the `adopted` and
  `skipped` lines, and exit 1 when nothing is adopted. The rewrite is S9a's, as the S9a check
  left it (D-061): `rewrite.AdoptFile(src, reads, flagsPath, pkg)` takes all of one file's reads
  at once, of every name (`rewrite.AdoptRead{Name, Key, Read}`), with the `rewrite.Pkg` that
  `pkgOf` in `apply_gate.go` builds (it gives `C` from the types), and returns the reads it
  skipped. So call it on every file first and drop each name with a skipped read (6.7), then
  again on the same original bytes with the names kept, and write those results; one call per
  name would look for the later names on lines an added import has moved. Basic first.

### S10 status
- **Goal:** compare the manifest with the flags the code checks.
- **Spec:** 6.8, and 8.2 for `env`; 6.3.3 and 6.3.2 were for the fixes below.
- **Tests:** `status` (2).
- **Done in S10-1:** both fixes below, each with its unit test (`cadf74b`, `a86e1aa`), checked by
  the review (D-063). Don't open `flags.go` or `routes.go` for them again: what is left is the
  `status` command, basic first.
- **Notes for `status`:** a fresh scan, as `apply` and `adopt` take one (`freshScan` in
  `internal/cli/apply.go`), never `.flagwire/scan.json` (D-062). From its `flags`, only the uses
  whose `sdk` is `flagwire` or `openfeature` count (not `launchdarkly` or `unleash`), merged by key
  across the two, each as `{"file", "line"}` without `func`, sorted by file, then line. The
  manifest comes from `internal/manifest`, and a flag in it may be of any type (5.2):
  `manifest.FlagOf` decodes `defaultValue` as a bool and fails on a string flag, so read the value
  as raw JSON. `default` in the JSON is that value as it is; the plain line says `on` or `off` for a
  boolean and the JSON value otherwise (Q22). `env` is `gen.EnvName(key, prefix)` with `env_prefix`
  from `internal/config` (`FLAG_` when unset, as `apply_gen.go` does). Every list is `[]` when
  empty, never `null`. `--check` prints the same output, with or without `--json`, then exits 1
  on drift. A new file `internal/cli/status.go`, with its `_test.go`.
- **First, a fix carried over from S4:** `scan` takes a file as importing a vendor SDK when any of
  its import paths contains `openfeature`, `launchdarkly` or `unleash` (`fileImports` and the
  `marker` fields in `src/internal/scan/flags.go`). 6.3.3 names the exact paths. `status` counts
  `openfeature` uses, so an app's own package named `openfeature` would turn up as undeclared
  flags. Before the `status` scripts, "the test" in `AGENTS.md`'s steps is a table-driven unit
  test in `src/`: for each SDK, a path from 6.3.3 is detected and a path that only contains the
  name (the examples in 6.3.3) isn't; commit the fix with it.
- **Second fix, from Q13:** a route-table entry counts only for the module's own struct types
  (6.3.2: a named type declared in the module, or a `struct{...}` written out in its code), in
  `routeTableEntry` (`src/internal/scan/routes.go`). A unit test: `&http.Server{Addr:
  "/run/app.sock", Handler: mux}` is not a route, and a module's own table type and an anonymous
  `[]struct{...}` table still are; then `scan-routes/advanced-route-tables` still passes.

## Tier 2 slices

Planned on 2026-12-13, before the first tier 2 session (D-066), with every script, fixture and
golden file read against the spec. Ten cards, one session each, in the priority order of
"Tier 2 priority" above; the dates are in "Sprint 2 schedule" below. Each is sized as D-047 and
D-053 say, by S8 to S10-2's numbers: a command of about 200 lines whose card names its traps took
26 to 49 minutes (S10-2, S8), and one that had to dig its reuse out of a 300-line function took
three hours (S9b). The cards carry at most two earlier defects each (D-053; S19, three, D-070). The stop rule holds:
about two hours without the card's first script passing, three if it committed in the last half
hour (D-025); then commit what is there and the next session goes on with the same card.

How a tier 2 card reads (S10-2's card showed the way, D-064):

- **Needs** says what the session needs from the owner's machine. A script marked `[net]` runs
  `go get`, so only the owner's machine runs it; every unit test stays offline (fakes: `httptest`
  servers, a stand-in program on `PATH` in `t.TempDir()`, apply's `stopAfterStep5`).
- **Reuse** names the functions to call, with their signatures as the code has them on
  2026-12-13. Call them; read a file by `grep -n '^func '` and the lines you change, never whole.
- **Traps** are the mistakes tier 1 made that this card invites. Each is a rule, not a hint.
- **First** is the unit test to write before anything else.
- Spec gaps found while planning were answered (Q23 to Q34, D-065) and are in the spec now.

### S16 provider
- **Goal:** first Q20 (D-060): a `flagwire.toml` that doesn't parse, or gives a key the wrong
  type, fails every command that reads it before any change, exit 1,
  `flagwire: flagwire.toml: <the parser's message>`. Then `flagwire provider add ofrep` and
  `flagwire provider list`.
- **Spec:** 5.1 (the last bullet, and `providers`), 7.6, 8.3; 6.5 (preconditions, steps 3, 6 to 8,
  "Commit") for what `provider add` shares with `apply`.
- **Tests:** `provider/basic-add-ofrep` (1). Before it, "the test" in `AGENTS.md`'s steps is a unit
  test per command for Q20.
- **Needs:** the network: the script runs `apply admin` and `provider add ofrep`, both `go get`
  (go-sdk v1.20.0, ofrep v0.1.7). Unit tests offline.
- **Reuse** (package `cli` unless named): `config.Load(dir string) (config.Config, error)` and
  `Config.OFREP() bool`; `manifest.Load(dir string) (*manifest.Manifest, error)` and
  `(*Manifest).Keys() []string`; `gen.ValidateKeys(keys []string) error`;
  `gitx.CheckApplyPreconditions(dir string, allowDirty, noCommit bool) error`;
  `verifyPrecheck(dir string) (config.Config, error)`; `newBackup() *backup` and
  `(*backup).record(path string) error`; `applyGen(dir string, b *backup, m *manifest.Manifest)
  (string, []string, error)`, which reads `flagwire.toml` again and writes `setup_ofrep.go` when
  `ofrep` is a provider; `applyStep6(dir string, ofrep bool) error`;
  `verifyCommandsOf(cfg config.Config) []string`; `applyStep7(dir string, commands []string)
  (string, error)`; `commitStep(dir string, b *backup, subject string, keys, branchKeys,
  verifyCommands []string, verified bool, cs *commitState) (string, string, string, error)`;
  `rollback(dir string, b *backup, cs *commitState, code int, err error) int`; `warnf`, `failf`,
  `registerDir`. A command is a `command{name, desc, flags, needsModule, needsInit, run}` in
  `commands()` (`commands.go`); `provider` needs the module and `init`.
- **Q20 first, one commit with its tests:** `config.Load` returns `flagwire.toml: <message>` for a
  parse or type error (no "parse" prefix), and every caller prints it as it is. Today
  `scan.flagsPackageRel` (`internal/scan/flags.go`) and `cli.modelConfigured` (`commands.go`) drop
  the error: `scan.BuildDoc` has to return it (scan exits 1), and `modelConfigured` becomes
  `(bool, error)` (propose exits 1). `apply`, `adopt` and `status` say `parse flagwire.toml: ...`
  today. A missing file stays a zero `Config` (scan works without `init`), and `init --force`
  still never reads the file (`runInit` doesn't call `config.Load`; keep it so). The unit tests:
  `scan`, `propose`, `apply`, `adopt` and `status` on a module whose `flagwire.toml` says
  `providers = "env"` exit 1 with that message and change nothing.
- **Then `provider add ofrep`, in a new file `internal/cli/provider.go`**, in this order:
  `add` with any name but `ofrep` is a usage error (exit 2); read `flagwire.toml` (Q20); when
  `ofrep` is already a provider print `provider ofrep is already enabled` and exit 0 (nothing to
  change, so before the git checks); the manifest's keys through section 8's check (exit 2); the
  git preconditions and `verifyPrecheck` as `apply` has them; back up `flagwire.toml`, add `ofrep`
  to `providers`; `applyGen` (it writes `setup_ofrep.go`; `flags.go` and `setup.go` don't change);
  record `go.mod` and `go.sum`, `applyStep6(dir, true)`; verify unless `--no-verify` or an empty
  `commands`; commit unless `--no-commit`, subject `feat(flags): add the ofrep flag provider`,
  `branchKeys` `[]string{"provider-ofrep"}` (so `flagwire/provider-ofrep`, or the current
  `flagwire/` branch). Output: `added provider ofrep`, then the `generated`, `verified` and
  `committed` lines (Q33). `list` prints `env`, then `ofrep` when it is there.
- **Traps:**
  - Don't rewrite `flagwire.toml` by encoding a `Config` with the TOML library: that drops the
    comments and the commented `[llm]` block and reorders keys. Change only the `providers` value:
    a function in `internal/config`, `AddProvider(data []byte, name string) ([]byte, error)`, that
    finds the top-level `providers` key (before the first `[table]`), replaces its array, one line
    or several, keeps a comment after it, adds `providers = ["env", "<name>"]` after the
    `flags_package` line when the key is missing, then parses the result to check it lists `name`.
    The script greps `providers\s*=\s*\["env",\s*"ofrep"\]`. Unit-test the template's file, a
    multi-line array, a trailing comment, a missing key and a commented `# providers` line.
  - The commit has no `Flags:` line (Q23): `commitMessageBody` (`apply_commit.go`) always writes
    one; make it leave the line out when `keys` is empty, and test that `apply`'s message is
    unchanged.
  - A failure in steps 6 to 8 goes through `rollback`, which also restores `flagwire.toml`: record
    it in the backup before editing it.
  - The second `provider add ofrep` in the script runs on a clean tree, but "already enabled"
    changes nothing and needs no git check, so it comes first.
- **First:** `TestConfigLoadParseError` (`internal/config`): a file with `providers = "env"` gives
  an error that starts `flagwire.toml: `.
- **Done when** `provider/basic-add-ofrep` and `make check` pass, and the tier 1 scripts still do.

### S17 flagd
- **Goal:** first D-064's two `status` defects (INT-067). Then `flagwire sync flagd`, the `flagd`
  field of `status`, and `flagwire toggle`, with `--k8s-configmap`.
- **Spec:** 7.7, 6.8 (the `flagd` field, the plain line), 5.1 (`flagd_file`), 4 (warnings on
  stderr, exit codes).
- **Tests:** `flagd/basic-sync`, then `flagd/standard-keep-and-remove` (it runs `status --json`
  too), `flagd/standard-toggle-in-place`, `flagd/advanced-k8s-configmap` (4).
- **Needs:** nothing from the network. The scripts need `ln` and `sh` (both on macOS).
- **The two defects first, each with a unit test, one commit each:** `undeclared` lists only keys
  checked through `flagwire` or `openfeature` (`statusUses` in `internal/cli/status.go` sets
  `keys[f.Key]` before its SDK filter; `TestStatusUses` asserts the wrong thing for a LaunchDarkly
  and an Unleash key: change that assertion, it is the defect, not the spec); and
  `defaultText(raw json.RawMessage) string` gives a non-boolean default as one line of compact
  JSON (`json.Compact`), where an object default that `flags.json` spreads over lines now prints
  over several.
- **Then a new package `internal/flagd`** (spec 9.1), pure functions on bytes, each unit-tested:
  `Sync(manifestFlags map[string]json.RawMessage, existing []byte) (out []byte, lines []Line,
  err error)` and `Toggle(data []byte, key, variant string) ([]byte, error)`, with the commands in
  `internal/cli/sync.go` and `internal/cli/toggle.go` (both need `init`, Q30). Basic first.
- **Reuse:** `config.Load` (`FlagdFile` is `""` when the file lacks it: the default is
  `flags.flagd.json`); `manifest.Load` and the raw `Flags` map (a flag may be of any type: decode
  `flagType` and `defaultValue` yourself, as `status` does; `manifest.FlagOf` fails on a string
  flag); `statusFlag` and `printStatus(sd statusDoc)` for the new field.
- **Traps:**
  - The written file must be byte for byte what the scripts `cmp`: two-space indent, keys sorted,
    final newline. Write it as `manifest.Write` does: top level and flags as
    `map[string]json.RawMessage`, `json.MarshalIndent(v, "", "  ")`, then `'\n'`. A new flag's
    entry is a struct whose fields are in sorted order (`defaultVariant`, `state`, `variants`) and
    whose variants map is `{"off": false, "on": true}`. Always write `$schema`.
  - A flag already in the file keeps its whole entry, and other top-level keys stay (Q25): keep
    them as `json.RawMessage`, never decode them into a struct that drops fields.
  - Write in place (`os.WriteFile` truncates the same file), never a temporary file and a rename:
    the toggle script checks a hard link sees the change, and the demo's flagd reads the file
    through a Docker bind mount. That holds for `sync` too.
  - A non-boolean manifest flag: the warning on stderr only (Q24); `! stdout 'banner-text'`.
  - Lines in key order (9.4): `added admin (on)`, `kept admin (off)`, `removed old-flag`, then
    `wrote <path>` with the path as given (`--file deploy/flags.json` prints
    `wrote deploy/flags.json`). `--dry-run`: `would add`, `would keep`, `would remove`, no `wrote`
    line, no write.
  - `status`'s `flagd` field only when the file exists (`omitempty` on a string that is otherwise
    never empty); its value is the entry's `defaultVariant` or `missing`; the plain line ends
    `  flagd <value>` (Q26). Every list stays `[]`.
  - `toggle`: check the value first (`on` or `off`, else exit 2), then the file (missing: exit 1,
    Q30's message), then the key (exit 1, 7.7's message). Output `<key>: <on|off> in <path>`.
    It changes only that flag's `defaultVariant`: decode the entry as `map[string]json.RawMessage`,
    set the one key, and write the file as `sync` does.
  - `--k8s-configmap`: two `exec.Command` runs, no shell, arguments exactly as 7.7 writes them,
    `--context CTX` first and only when given, `--namespace` defaulting to `default`; the first
    one's stdout is the second one's stdin; pass the file's absolute path in
    `--from-file=flags.flagd.json=<path>`. A failing `kubectl` exits 1 with its stderr.
- **First:** `TestStatusUndeclaredSDKs` for the first defect (the changed `TestStatusUses` can be
  it). Then `TestSyncNew` in `internal/flagd`: the basic script's manifest in, its `want.flagd.json`
  out, byte for byte.
- **Done when** the four `flagd` scripts, the two `status` scripts, the unit tests this card names
  (`TestStatusUndeclaredSDKs` or the changed `TestStatusUses`, one for the one-line default,
  `TestSyncNew`, one for `Toggle`) and `make check` pass. The unit tests are part of the card, not
  extras after the scripts: S16 wrote two of the Q20 tests its card asked for, and the one defect
  it left was in the commands it didn't test (D-068).

### S18 deploy
- **Goal:** `flagwire deploy snippet compose|k8s` prints the text in `tests/golden/deploy/`.
- **Spec:** 7.8 (the golden files are part of it), Q29's paragraph.
- **Tests:** `deploy/basic-compose`, `deploy/standard-k8s` (2).
- **Needs:** nothing from the network.
- **First, two defects from S16 (D-068), each with its unit test, one commit each, before the
  snippets:**
  - 5.1's line for a bad `flagwire.toml` is exact, but `apply`, `adopt` and `status` print
    `flagwire: scan module: flagwire.toml: ...`: `freshScan` (`internal/cli/apply.go`) and
    `adoptScan` (`internal/cli/adopt.go`) wrap `scan.BuildDoc`'s error in `scan module: %w`.
    Return `BuildDoc`'s error as it is (keep `load module: %w` on `load.Load`'s). The test:
    `freshScan` and `adoptScan` on a module whose `flagwire.toml` says `providers = "env"` give an
    error that starts `flagwire.toml: `.
  - 5.1: `env` is always a provider. `runProviderList` (`internal/cli/provider.go`) prints the
    array as it is, so a file without a `providers` key prints nothing; it prints `env` first,
    then every other provider in the file's order (`env`, `ofrep`), whatever the array holds (no
    key, `[]`, `["ofrep"]`). `config.AddProvider` (`internal/config/provider.go`) puts `"env"`
    first when an existing array lacks it, so `providers = []` gives `["env", "ofrep"]`. The case
    "no flagwire.toml prints nothing" in `TestRunProviderList` asserts the defect: change it to
    `env`, and add a file without the key and one with `[]`; add `[]` to `TestAddProvider`.
- **Reuse:** `config.Load` (`FlagdFile`, default `flags.flagd.json`); `registerDir`; the command
  needs `init` (Q30). Code in `internal/flagd/snippet.go` (9.1), the command in
  `internal/cli/deploy.go`.
- **Traps:**
  - The output is compared with `cmp stdout`: every space, comment and the final newline. Build
    the templates from the golden files (they are the spec), with `--app`, `--image` and the file
    as the only parameters; the program must never read `tests/` at run time. A unit test may read
    the golden files to compare (S7b's did).
  - Compose: the service is `  <app>:`, the volume source `./<file>`, and the first comment line
    names `<file>` (Q29); the in-container path stays `/etc/flagd/flags.flagd.json`.
  - Kubernetes: the ConfigMap is `<app>-flags`, its key `flags.flagd.json`; the second comment line
    names `<app>-flags` too; each line of the file's current content is indented four spaces, and
    the file's final newline must not become a line of four spaces. A missing file: exit 1,
    `flagwire: <file> does not exist; run flagwire sync flagd`, before printing anything.
- **Reuse for the file:** resolve it as `runToggle` does (`internal/cli/toggle.go`): `--file`, else
  `cfg.FlagdFile`, else `flags.flagd.json`; read `filepath.Join(dir, file)`; name `file` as given
  in messages. Its missing-file message is the same text as `toggle`'s.
- **First:** the `freshScan`/`adoptScan` test above. Then, for the snippets,
  `TestComposeSnippet`: defaults in, `tests/golden/deploy/compose-app.yaml` out; and
  `TestK8sSnippet`: `tests/golden/deploy/k8s-flags.flagd.json` in as it is, final newline
  included, `--app glas`, `k8s-glas.yaml` out. A unit test takes the script's own input whole:
  S17's `TestSyncNew` left out the string flag's `defaultValue`, so it passed over the bug the
  basic script then hit (`e33f676`, D-069).
- **Done when** the two fixes' unit tests, `TestComposeSnippet`, `TestK8sSnippet`, both `deploy`
  scripts and `make check` pass, and the `provider`, `flagd` and tier 1 scripts still do.

### S19 Glas
- **Goal:** the whole flow on Glas v0.1.0: `e2e-glas` (2). Then the demo is the owner's (UX tests
  U13 and U15, Q1).
- **Spec:** everything the scripts touch: 6.3, 6.4, 6.5, 6.8, 7.8.
- **Tests:** `e2e-glas/standard-scan-and-propose`, `e2e-glas/advanced-apply-admin` (2). The advanced
  script first adds go-sdk's row to Glas's `docs/LICENSES.md`, since Glas's own
  `TestModulesHaveLicenceEntries` fails on a module in `go.mod` without one (INT-069).
- **The scripts pass already; the three defects are the work.** S18's check ran both scripts on
  S18's code and the real Glas: they pass (D-070; only `go get`, `go mod tidy` and one `go list`
  were stood in for). So the first run should pass, and that isn't the end of the session: fix the
  defects below, run the scripts again, then step 9.
- **First, three defects, each with its unit tests, one commit each.** The demo's `sync flagd` and
  `toggle` run this code. The first two (S17, D-069) are in `internal/flagd/flagd.go`:
  - JSON `null` makes `Sync` and `Toggle` panic (exit 2 and a Go stack trace, against "no panics
    on bad input"): a file that is `null`, `{"flags": null}` (`json.Unmarshal` sets a map to nil
    on `null`), or a flag whose entry is `null` (`Toggle` assigns into its nil map). `parseExisting`
    refuses a top level, a `flags` value or a flag entry that isn't a JSON object. Each of its
    errors wraps an exported `ErrBadFile` (beside `ErrFlagNotFound`), since the package doesn't
    know the file's name and the commands print it (7.7): `runSyncFlagd` prints `<file>: <err>`
    when `errors.Is(err, flagd.ErrBadFile)` and the error alone otherwise (a bad manifest);
    `runToggle` prints `<file>: <err>` for every error but `ErrFlagNotFound`. The tests:
    `TestSyncNull` and `TestToggleNull`, those three files each give an `ErrBadFile` and no panic.
  - `json.Marshal` and `json.MarshalIndent` escape `<`, `>` and `&` as `\u003c`, `\u003e` and
    `\u0026`, inside a `json.RawMessage` too, so a kept entry's targeting (JSONLogic's `<` and `>`)
    and other top-level keys such as `$evaluators` aren't kept as written (7.7), and `toggle`
    changes lines besides the one `defaultVariant`. Encode through one helper:
    `json.NewEncoder` with `SetEscapeHTML(false)`, plus `SetIndent("", "  ")` for the whole file
    (`Encode` adds the final newline), and the same encoder for the `flags` map and the toggled
    entry. The test: `TestSyncKeepsTargeting`: a file in flagwire's own format (two-space indent,
    keys sorted, as `Sync` writes it) whose `admin` has
    `"targeting": {"if": [{"<": [{"var": "age"}, 18]}, "on", "off"]}` and which has a
    `$evaluators` key holding `"a&b"`: `Sync` with `admin` in the manifest gives the same bytes
    back, and `Toggle` to the other variant changes only `admin`'s `defaultVariant` line.
  - The third (D-070, Q36): an absolute `--file` or `flagd_file` lands under the module:
    `sync flagd --file /tmp/x.json` writes `<dir>/tmp/x.json` and prints `wrote /tmp/x.json`. Add
    `flagdPath(dir, file string) string` in `internal/cli/flagdfile.go`: `file` when
    `filepath.IsAbs(file)`, else `filepath.Join(dir, file)`. Call it in place of that `Join` in
    `sync.go`, `toggle.go`, `deploy.go` and `loadFlagdVariants` (`status.go`), and change nothing
    else there: `loadFlagdVariants(dir, path)` keeps its arguments, its test calls it.
    `ComposeSnippet` prints an absolute file as the volume's source without `./` (7.8). The tests:
    `TestFlagdPath` (one relative, one absolute), and `TestRunDeploy` in
    `internal/cli/deploy_test.go`, which S18 left out (`AGENTS.md`: every new file of code gets a
    `_test.go`): a table that runs `runDeploy` as `captureSync` (`sync_test.go`) runs `runSync`,
    on a module whose `flagwire.toml` has `flagd_file = "ops/f.json"`: the first comment and the
    volume line for `flagd_file`, for `--file deploy/flags.json` and for an absolute `--file`;
    `k8s` with the file's content; and exit 1 for a missing file, exit 2 for no kind, an unknown
    kind and an extra argument, each with nothing on stdout.
- **Needs:** a Glas checkout at tag `v0.1.0` that the agent may read, so under `/tmp` (D-049):
  before starting OpenCode the owner runs
  `git clone --branch v0.1.0 https://github.com/bjaksic84/glas.git /tmp/glas-v0.1.0` and
  `export FLAGWIRE_GLAS_DIR=/tmp/glas-v0.1.0`, in the same shell. The network (Glas's modules,
  go-sdk). Glas's `go test ./...` runs its unit tests only (integration tests are behind a build
  tag), so no Docker. Without `FLAGWIRE_GLAS_DIR` both scripts are skipped, and `make test` still
  prints `ok`, so write the variable in front of each command:
  `FLAGWIRE_GLAS_DIR=/tmp/glas-v0.1.0 make test T=e2e-glas`, and at step 9
  `FLAGWIRE_GLAS_DIR=/tmp/glas-v0.1.0 make score SUMMARY=../.score/score.md`, whose table must say
  `e2e-glas 2/2` and `skipped: 0`. A run of the scripts that takes under two seconds was skipped.
- **Expected:** the standard script needs nothing new (tier 1's scan and propose, checked against
  Glas's files: `GET /admin/users` at `internal/auth/admin.go:37`, `GET /login` at
  `cmd/glas/serve.go:99`, six `/admin` routes). The advanced one needs S18's `deploy snippet` and
  the fixed script. A failure here is most likely the real `go get` or `go mod tidy` on Glas, the
  part S18's check couldn't run.
- **Traps:**
  - Glas is never edited by hand to make a script pass, and nothing Glas-specific goes into `src/`
    (no file names, routes or module paths of Glas). A failure that needs either is a question for
    `STATUS.md`.
  - `apply` on Glas runs Glas's own `go test ./...` as verification: about half a minute with warm
    caches, a few minutes the first time; it isn't a hang. Read the failing command's last 30 lines
    in flagwire's output before anything else.
- **First:** `TestSyncNull`, then `TestSyncKeepsTargeting`, then `TestFlagdPath` and
  `TestRunDeploy` (above). After them, no new unit test unless a failure needs a fix; then a unit
  test that reproduces it on a small module in `t.TempDir()`, never on Glas.
- **Done when** the three fixes' unit tests (`TestSyncNull`, `TestToggleNull`,
  `TestSyncKeepsTargeting`, `TestFlagdPath`, `TestRunDeploy`), both `e2e-glas` scripts with
  `FLAGWIRE_GLAS_DIR` set, and `make check` pass, and the `flagd`, `deploy` and `status` scripts
  still do.

### S15 pr
- **Goal:** `flagwire pr` pushes the `flagwire/` branch and opens a pull request whose body is 7.5's
  text.
- **Spec:** 7.5, 7.4 (`FLAGWIRE_GITHUB_TOKEN`, `FLAGWIRE_GITHUB_API_URL`), 8.2 (`env`); 7.7 for the
  two defects.
- **Tests:** `pr/basic-opens-pr`, `pr/standard-preconditions-and-options`,
  `pr/advanced-several-commits` (3). Run them with `make test T='pr$$'` (and `T='pr$$/basic'`): `T` is
  a regular expression, so `T=pr` also runs `propose`, `propose-llm` and `provider`, whose failures
  belong to S13.
- **Needs:** nothing from the network: a fake GitHub (`fakegithub`) and a local bare remote.
- **First, two small defects S19 left (D-071), each with its unit tests, one commit each:**
  - `internal/flagd/flagd.go`: `sync flagd` on a file whose JSON is broken (`{"flags": {`, `{} x`) or
    whose entry has the wrong shape (`"defaultVariant": 3`) prints `flagwire: parse flagd file: ...`
    without the file's name (7.7). `runSyncFlagd` adds the name to an `ErrBadFile`, so wrap it in the
    errors of `parseExisting`'s two `json.Unmarshal` calls and in `Sync`'s `parse flagd entry`:
    `fmt.Errorf("%w: %v", ErrBadFile, err)`. And check the entries in `sortedKeys(flags)` order: with
    two bad entries the message changes from run to run now. The tests: `TestSyncBadJSON`, those three
    files each give an `ErrBadFile`, and `{"flags": {"c": 1, "a": null}}` names `"a"` twenty times in
    a row; and `TestToggleKeepsTargeting`: a file as `Sync` writes it (two-space indent, keys sorted)
    with a `$evaluators` key holding `"a&b"` and an `admin` whose targeting is
    `{"if": [{"<": [{"var": "age"}, 18]}, "on", "off"]}`: `Sync` gives the same bytes back, and
    `Toggle` to `off` the same bytes but for `admin`'s `defaultVariant` line. Compare whole files;
    no test fails today when `Toggle` escapes `<`.
  - `internal/cli/deploy.go`: delete `splitArgs`. `Run` (`cli.go`) has already called `splitFlags`,
    which takes flags anywhere, so `runDeploy` gets `snippet` and the kind alone and reads `args` as
    before S19. The mistake was in `deploy_test.go`: `captureDeploy` calls
    `pos, err := splitFlags(fs, args)`, as `Run` does, and passes `pos`. The tests:
    `TestDeployComposeLines`, the comment, volume, app and image lines written out as text for
    `flagd_file` and for `--file /abs/f.json --app web --image img:1` (`TestRunDeploy` compares with
    `flagd.ComposeSnippet`, the function it tests, so a `./` before an absolute path passes); and
    `TestAbsoluteFlagdFile` in `flagdfile_test.go`: a module whose `flagd_file` is an absolute path
    in a second `t.TempDir()`, which `captureSync`, `captureToggle`, `loadFlagdVariants` and
    `captureDeploy` with `snippet k8s` all use. Then `make test T=flagd` and `T=deploy`.
- **Order, each step committed with its tests:** (1) the body, in `internal/cli/pr_body.go`: the
  flagwire commits out of the branch's messages, and a pure function
  `prBody(flags []prFlag, verified, version string) string`; (2) `internal/github`:
  `New(apiURL, token string) *Client`,
  `(*Client).DefaultBranch(owner, repo string) (string, error)`,
  `(*Client).CreatePull(owner, repo string, p Pull) (htmlURL string, err error)`, tested against
  an `httptest` server; (3) the token: `internal/auth.Token() (token string, ok bool, err error)`
  reads `FLAGWIRE_GITHUB_TOKEN`, else `$FLAGWIRE_CONFIG_DIR/credentials.json` when
  `FLAGWIRE_KEYRING=file` (S14 adds the keychain); (4) git, in a new `internal/gitx/pr.go`; (5) the
  command in `internal/cli/pr.go` (`needsModule` and `needsInit` true), basic, standard, advanced.
- **Size:** about 450 lines of code in those five files, none over about 170, and about as many of tests
  (D-071). One file a step.
- **Reuse:** `freshScan(dir string) (*load.Module, *scan.ScanDoc, error)` for the sites (its
  `Flags` with `SDK == "flagwire"`); `manifest.Load`, `config.Load` and `gen.EnvName(key,
  envPrefix string) string` (`FLAG_` when `env_prefix` is unset, as `status` does);
  `gitx.Current(dir string) (string, error)`; the rest of git goes in new `internal/gitx`
  functions. Its unexported `run` returns stdout and stderr together: for output you parse (`log`,
  `remote get-url`, `status`) use stdout alone (`cmd.Output()`), or a warning of git's ends up in a
  title or a URL.
- **Traps:**
  - Commits and trailers: one `git log --format=%B%x01 <range>` (newest first), split by the
    separator. A flagwire commit has both `Generated-by: flagwire <version>` and `Flags:` (Q23);
    `docs: add notes` has neither. Title, `Verified:` and the version come from the newest flagwire
    commit; the flags are the union of every one's `Flags:` (comma-separated), sorted.
  - The range (Q27): `<remote>/<base>..HEAD` if `git rev-parse --verify --quiet` finds that ref,
    else `<base>..HEAD` if it finds that one, else `HEAD`. The standard script's `--base develop`
    has neither and must still succeed.
  - A key that `flags.json` no longer has stays out of the body; with none left, or no flagwire
    commit at all, exit 1 with 7.5's `no flagwire flags on <branch>` (Q37). Work out the title and
    the body before the push: a refused `pr` pushes nothing.
  - `GET /repos/OWNER/NAME` only without `--base` (the standard script greps that it didn't
    happen). Owner and name from the remote's fetch URL (`git remote get-url <remote>`), both
    shapes, `.git` or not; the push uses the remote, whose push URL may differ.
  - A remote's URL can hold a token (`https://x-access-token:TOKEN@github.com/octo/shop.git`). Drop
    the user and password before you match or print it: `url.Parse`, `u.User = nil`, `u.String()`;
    when it doesn't parse (`git@github.com:...`), keep it as it is.
  - Preconditions in 7.5's order, each with its exact message. The standard script checks only the
    exit code for the dirty tree and the missing remote, so `TestRunPRRefuses` checks the texts.
    pr's dirty-tree message has no ", or pass --allow-dirty": don't reuse
    `CheckApplyPreconditions`' text; add a `gitx.CheckClean(dir string) error` with pr's message and
    let `CheckApplyPreconditions` keep its own.
  - The body is compared with `cmp`: `Default` is `on` or `off`; `Sites` is the number of uses;
    the Sites line lists `` `file:line` `` joined by `, `; the example variable is the first row's;
    the final newline. The sites come from the scan of the code as it is now, so line numbers are
    the gated file's (16 and 17 in the scripts, not 6.5's 15 and 16).
  - The scan of the scripts' modules doesn't type-check (go-sdk isn't in their `go.sum`); the
    `flagwire` uses are syntactic (6.3.3) and still found. The loader's warning on stderr is fine;
    don't fail on it.
  - The request: `Authorization: Bearer <token>`; JSON with `title`, `head`, `base`, `body` and
    `"draft"` always present, `false` included (no `omitempty`). An answer that isn't 2xx: exit 1
    with the status, GitHub's `message` and its `errors[].message`, which is where "A pull request
    already exists for ..." comes. Print only `opened <html_url>`; never the token, in output or in
    an error.
- **First, after the defects:** `TestPRBodyBasic`: the basic script's commit message and manifest,
  the site lines 16 and 17, give its `want-body.md` byte for byte, written out in the test.
- **Done when** these pass: the defects' four tests; `TestPRBodyBasic`; `TestFlagwireCommits` (the
  advanced script's three messages, and one with `Generated-by:` alone, left out); `TestClient`
  (the header, `"draft":false`, the default branch, a 422's message, no token in an error);
  `TestToken` (the variable, the file, neither); `TestPRRepo` (both URL shapes with and without
  `.git`, one with a token, a GitLab URL with a token, whose message doesn't hold it, no remote); `TestRunPRRefuses` (each of 7.5's refusals
  with its exact text on a repository in `t.TempDir()`, and no request sent); the three `pr` scripts
  and `make check`; and the `flagd` and `deploy` scripts still do.

### S14 auth
- **Goal:** `flagwire auth login github [--token-stdin] [--with-gh]`, `auth status`,
  `auth logout github`, with storage in a file or the OS keychain.
- **Spec:** 7.4, 4 (never print a token), 9.2 (`github.com/zalando/go-keyring`); 7.5 for the
  defects.
- **Tests:** `auth/basic-token-stdin`, `auth/advanced-gh-and-env`, then
  `auth/standard-device-flow` (3; its grep was fixed, INT-068). `make test T=auth` runs these three
  alone; `pr`'s are `make test T='pr$$'` (two dollar signs, single quotes).
- **Needs:** the network once, for the keychain library (step 1). The scripts are offline (a fake
  GitHub, a fake `gh`).
- **First, two small defects S15 left in `pr` (D-072), one commit with its unit tests:**
  - `internal/cli/pr.go`: when `client.DefaultBranch` fails, `pr` goes on with `main`: after a 500
    the pull request opens against the wrong branch, and a rejected token shows only after the push.
    An error is exit 1 before the push (7.5, Q38): `failf(ExitFail, "default branch of %s/%s: %v;
    pass --base BRANCH", owner, name, err)`. `main` stays for an answer without `default_branch`.
  - `internal/gitx/pr.go`: `sanitizeURL` returns a URL that `url.Parse` refuses as it is, with its
    password (`https://oauth2:glpat%SECRET@gitlab.com/g/p.git`). Then, if it has `://`, drop what is
    between `://` and the last `@`.
  - `TestRunPR`, in a new `internal/cli/pr_run_test.go` (about 140 lines): S15's unit tests check
    three of 7.5's refusals and nothing after them. A table that runs `capturePR` with `--remote up`
    on `commitRepo` switched to `flagwire/two`: the remote `up` fetches from
    `https://x-access-token:TOKEN@github.com/octo/shop.git` and pushes to a bare repository in a
    second `t.TempDir()`; `flagwire.toml` has `env_prefix = "SHOP_"`; `flags.json` has `old` (true)
    and `new` (false); two flagwire commits, `Flags: old, gone`, then `Flags: new`. No Go code is
    needed (`Sites` is 0). An `httptest` server (`FLAGWIRE_GITHUB_API_URL`) records each request and answers `trunk` as the
    default branch. Check the exit code, the output, the requests, whether the bare repository got
    the branch, the body's rows and `base`:
    - as it is: `opened ...`, rows `new` (off, `SHOP_NEW`) and `old` (on, `SHOP_OLD`), base `trunk`;
    - `refs/remotes/up/main` set to `HEAD~1` with `--base main`: only `new`, and no GET;
    - GET answers 500: exit 1, nothing pushed, no POST. POST answers 422: exit 1 with its message;
    - the push URL is `/nonexistent.git`: exit 1 with git's message, no POST;
    - `--base flagwire/two` (no commit in the range), and a third commit that empties `flags.json`:
      `flagwire: no flagwire flags on flagwire/two`, nothing pushed;
    - `--remote nope`; `up` fetching from the GitLab URL above; a branch `flagwire-two`: 7.5's
      texts whole and no request. In every case neither `TOKEN`, `SECRET` nor flagwire's own token is
      in the output.
  - `TestFlagwireCommits` gains three messages that it must leave out: one with `Generated-by:
    flagwire dev` alone, one with `Flags: beta` alone, one with `Flags: beta` and `Generated-by:
    sometool 1.0`.
- **Order, each step committed with its tests:**
  1. Storage, in `internal/auth/auth.go`: `Cred{Token, Login string}`, `Load() (Cred, bool,
     error)`, `Save(Cred) error`, `Delete() error`; the file when `FLAGWIRE_KEYRING=file`, else the
     keychain (service `flagwire`, account `github`). S15's `Token() string` becomes `Token()
     (string, error)` and reads through `Load`; `pr` prints its error and exits 1. The file is
     `$FLAGWIRE_CONFIG_DIR/credentials.json`, else `flagwire/credentials.json` under
     `os.UserConfigDir()` (`Token` forgets `flagwire/` today).
  2. `internal/github/user.go`: `(*Client).User() (login string, err error)`; a 401 is an exported
     `ErrUnauthorized`, whose text is `github rejected the token`. `User` checks for the 401 itself:
     through `get` it would come out as `apiError`'s text, which `pr` keeps.
  3. `internal/cli/auth.go`: `authCommand()`, before `pr` in `commands.go`; `login github
     --token-stdin`, `status`, `logout github` (basic).
  4. `--with-gh` (advanced).
  5. `internal/github/device.go`: `RequestDeviceCode(oauthURL, clientID string) (DeviceCode,
     error)` and `PollToken(oauthURL, clientID string, d DeviceCode) (token string, err error)`
     (standard). It waits through a package variable `sleep = time.Sleep`, which the test replaces.
- **Size:** about 400 lines of code in those four files, the largest 140, and 200 of tests; the
  `pr` defects are 10 lines and `TestRunPR` (D-072). One file a step. If two hours pass, step 5 is
  the next session's.
- **Reuse:** `github.New(token, base string) *Client`, called as `pr` does with
  `os.Getenv("FLAGWIRE_GITHUB_API_URL")`; its `get(url string, out any) error` and `apiError(resp
  *http.Response) error`; `failf`; in tests `capture(t, args)` (`cli_test.go`), which runs `Main`,
  and `capturePR`, `git`, `commitRepo`.
- **Traps:**
  - The library: write the import first, then `go -C src get github.com/zalando/go-keyring@v0.2.8`
    and `go -C src mod tidy` (tidy drops a module that nothing imports). `docs/LICENSES.md` has its
    rows already, each licence read at its version.
  - **The tests never touch the real keychain.** The library has a stand-in: put `func init() {
    keyring.MockInit() }` in `internal/auth/auth_test.go` and in a new `internal/cli/auth_test.go`.
    Without it, S15's `TestToken` ("neither") and `TestRunPRRefuses` ("no token") read the
    machine's keychain as soon as `Token` does: they fail in CI, which has none, and a test that
    deletes would log the owner out.
  - The keychain entry is the JSON `{"token": "...", "login": "..."}`, since `status` prints the
    login from storage alone. `keyring.ErrNotFound` is "nothing stored"; any other error is exit 1
    with the reason, never `not logged in`. So is a `credentials.json` that isn't JSON.
  - `credentials.json` is `{"github": {"token": "...", "login": "..."}}`, mode 0600 also when the
    file existed with another mode (`os.WriteFile` keeps the old one, so `Chmod` too), its folder
    created when missing.
  - `auth` reads no module: `needsModule` false and no `--dir`. The scripts run it in a folder
    without `go.mod`. Anything but `login github`, `status` and `logout github` is exit 2 (`auth`,
    `auth login`, `auth login gitlab`, `auth status x`), and so are both login flags at once.
  - No token in any output: not in `logged in` lines, not in errors, not in `status`. A rejected
    token stores nothing and leaves what was stored. An empty first line of stdin is exit 1.
  - `status` reads storage only, and `FLAGWIRE_GITHUB_TOKEN` comes first (`github: using
    FLAGWIRE_GITHUB_TOKEN`). `logout` succeeds when nothing is stored (Q31).
  - The default client id is the owner's OAuth app's (Q4, public): `var defaultClientID =
    "Ov23lisKajwjYEp8f5xe"` in `internal/cli/auth.go`; `FLAGWIRE_GITHUB_CLIENT_ID` comes first. It
    is a variable so that `TestRunAuth` can empty it for 7.4's missing-id error, and put it back.
  - With a default id, `auth login github` alone talks to the real GitHub. Never run it by hand, and
    in a test only with `FLAGWIRE_GITHUB_OAUTH_URL` set to an `httptest` server.
  - The device flow posts forms (`application/x-www-form-urlencoded`) with `Accept:
    application/json`; GitHub answers 200 with an `error` field while waiting: keep polling on
    `authorization_pending`, add 5 seconds on `slow_down`, stop with exit 1 on `expired_token`,
    `access_denied` and any other `error`, with its `error_description` (`device_flow_disabled`
    when the app has it off). Wait `interval` seconds before each poll, the first included (the fake
    answers `interval: 1`; 5 when it is missing), and count the seconds waited against
    `expires_in`, without a clock.
  - `--with-gh` runs `gh auth token` (no shell) and trims the newline; a failure exits 1 with gh's
    stderr.
- **First, after the defects:** `TestFileStoreRoundTrip` in `internal/auth`: a `credentials.json`
  that exists with mode 0644, then `Save`, `Load`, the mode 0600, `Delete` twice.
- **Done when** these pass: `TestRunPR` and `TestFlagwireCommits` as above;
  `TestFileStoreRoundTrip`; `TestKeychainRoundTrip` (`FLAGWIRE_KEYRING` empty: `Save`, `Token`,
  `Delete`); `TestDefaultDir` (`HOME` in `t.TempDir()`, `FLAGWIRE_CONFIG_DIR` empty: the file's
  folder is `flagwire`); `TestDeviceFlow` (an `httptest` server and a recorded `sleep`: pending, then
  `slow_down`, then a token waits 1, 1 and 6 seconds; denied; expired; never approved with
  `expires_in` 3; `device_flow_disabled`); `TestRunAuth` (through `capture`: the exit 2 cases, the
  missing client id's text with `defaultClientID` emptied, a login, a rejected token after it with `status` still naming the first,
  a `gh` that fails, `logout` twice); the three `auth` scripts, the three `pr` scripts and `make
  check`.

### S13 propose with a model
- **Goal:** `propose` asks the configured model (5.1), checks its answer, asks again with the
  problems, falls back to the heuristic after three invalid answers, and fails clearly when the
  model can't be reached.
- **Spec:** 7.3, 6.4 (the document and the heuristic), 5.1 (`[llm]` and `FLAGWIRE_LLM_*`).
- **Tests:** `propose-llm/basic-valid-reply`, `propose-llm/standard-retry`,
  `propose-llm/advanced-fallback-and-errors` (3): `make test T=propose-llm`. The tier 1 scripts are
  `make test T='propose$$'`.
- **Needs:** nothing from the network: a fake chat server (`fakellm`). After the session the owner
  runs UX test U10 with LM Studio (EXPERIMENT.md's fifth question) and reviews the prompt.
- **First, one small defect, its own commit (D-072):** `init`, `scan`, `propose`, `status`, `pr` and
  `version` accept an argument they don't take: `flagwire pr foo` opens the pull request, where
  section 4 says exit 2. Add `noArgs bool` to `command` (`cli.go`), set it for those six in
  `commands.go`, and refuse in `Main` right after `splitFlags`: `failf(ExitUsage, "%s takes no
  arguments", cmd.name)`, as `provider list` says. The test: `TestNoArguments`, each of the six with
  `extra` through `capture`: exit 2, the exact line, nothing on stdout.
- **Order, each step committed with its tests:**
  1. `internal/llm/chat.go`: `Message{Role, Content string}`, `Request{Model string, Temperature
     float64, Messages []Message, ResponseFormat json.RawMessage}` with its JSON names, and
     `Chat(ctx context.Context, baseURL, apiKey string, req Request) (content string, err error)`,
     which returns `choices[0].message.content`.
  2. `internal/propose/validate.go`: `StripFence(s string) string` and `Validate(doc scan.ScanDoc,
     content string) (features []scan.Feature, problems []string)`; `doc` is the document that was
     sent.
  3. `internal/propose/model.go`: the prompt (`//go:embed prompts/propose.v1.md`), the schema as a
     constant, and `Ask(baseURL, model, apiKey string, doc scan.ScanDoc) (features []scan.Feature, ok
     bool, err error)`: at most three requests; `ok` is false after three invalid answers, `err` is
     the model out of reach. A package variable `timeout = 5 * time.Minute`, one for each request.
  4. `runPropose`: move it with its three helpers from `commands.go` (250 lines) to a new
     `internal/cli/propose.go`, then call `Ask` between the scan and the output.
- **Size:** about 240 lines of code, none of the files over 100, and about as many of tests
  (D-073). One file a step.
- **Reuse:** `scan.ProposeHeuristic(doc scan.ScanDoc) scan.ProposalsDoc` for the fallback;
  `scan.ProposalsDoc{Schema, Source, Model string, Features []Feature}` (its `Model` is `omitempty`);
  `scan.Feature{Key, Description string, Candidates, Toggles []string}`; `scan.Toggle` has `ID`,
  `Kind` (`"env"` or `"cli-flag"`) and `Boolean`; `writeProposalsJSON(dir string, data []byte) error`;
  `config.Load(dir string) (config.Config, error)` and its `ModelConfigured() bool`; `failf`, `warnf`;
  in tests `capture(t, args)` (`cli_test.go`).
- **Traps:**
  - `config.Config.LLM` is a pointer: nil when only `FLAGWIRE_LLM_BASE_URL` is set, as in all three
    scripts. Read `BaseURL` and `Model` from it when it isn't nil, then let each variable that isn't
    empty win. A base URL or a model name still empty is exit 1 with 7.3's two messages, before the
    scan; never with `--no-llm`.
  - `--no-llm` sends nothing at all (the script checks the fake saw no request).
  - The request body: `"temperature": 0` present (no `omitempty` on a zero); `response_format` is
    `{"type": "json_schema", "json_schema": {"name": "flagwire_proposals", "strict": true, "schema":
    ...}}`, the schema with every property required and `additionalProperties: false` on both objects;
    `Authorization: Bearer <key>` only when a key is set. A base URL may end in `/`: trim it for the
    request, print it as configured.
  - The user message is a new `scan.ScanDoc` with the candidates and only the toggles of kind `env`
    that are boolean, `Flags` an empty list. Build a new slice; filtering `doc.Toggles` in place
    breaks the fallback. `SHOP_ADDR` (a string toggle) must appear nowhere in the request, the prompt
    included.
  - The problems, one line each: `not a JSON object with a "features" array: <reason>` (alone; text,
    `{}`, `null` and `[]` all give it), `bad key "Admin": want ^[a-z][a-z0-9-]{0,40}$`, `duplicate key
    "a"`, `unknown candidate "route:GET /nope"`, `unknown toggle "env:ADDR"`, `"route:GET /a" is in two
    features`, `feature "a" names no candidate or toggle`. The standard script greps the fourth.
  - A retry resends the conversation: the model's reply as it came, as an assistant message, then one
    user message with each problem on its own line (Q32).
  - At most three requests: the advanced script's fourth answer is valid and must never be asked
    for. After three invalid answers: 7.3's warning on stderr, the heuristic's document, exit 0.
  - An HTTP error, no answer, or a 200 without `choices`, also on a retry: exit 1 with 7.3's message,
    the reason with the status and the answer's `error.message`, never the key; `proposals.json`
    stays as it was. A 5-minute timeout per request (Q32).
  - Valid output: `source` `llm`, `model` the configured model's name, features sorted by key,
    their ids sorted and each once, empty lists as `[]`, descriptions on one line.
  - The prompt says: the answer is only the JSON object; one feature for each thing a team would
    switch on or off together; ids copied exactly, each in at most one feature; health checks, static
    files and the start page left out; keys as in the schema's pattern; a description of a few words
    without a final full stop.
- **First, after the defect:** `TestChat`, against an `httptest` server.
- **Done when** these pass:
  - `TestNoArguments`, as above;
  - `TestChat`: the path with a base URL that ends in `/`, the body (`"temperature":0`), the key's
    header and none without a key; errors for 401 with `{"error": {"message": "bad key"}}` (status and
    message in it), for a 200 that is HTML, and for `{}`; the key in no error;
  - `TestStripFence`: the standard script's fenced answer, a fence without `json`, no fence, and text
    before a fence, which stays as it is;
  - `TestValidate`: a document with candidates `route:GET /a` and `route:GET /b` and toggles
    `env:FEATURE_X` (boolean); each problem above with its exact line; an id twice in one feature kept
    once; a description with a line break; features and ids that come unsorted;
  - `TestAsk`, in `internal/propose`, on an `httptest` server that answers from a list, with
    `TestValidate`'s document plus toggles `env:ADDR` (not boolean) and `flag:verbose` (kind `cli-flag`,
    boolean): a valid answer; an invalid then a valid one (the second request's roles are system, user,
    assistant, user); three invalid ones and a fourth that is never asked for; 503 on the second
    request; a server slower than `timeout`, set to 200 ms; `ADDR`, `verbose` and the key in no body;
  - `TestProposeModel`, through `capture` on a module in `t.TempDir()` (`go.mod`, `flagwire.toml`, and a
    `main.go` with `http.HandleFunc("GET /a", h)`), the three `FLAGWIRE_LLM_*` emptied with `t.Setenv`:
    `[llm]` in the file alone gives `source` `llm` and the line `a  d`; then 503, exit 1 with 7.3's
    message and the `proposals.json` of before; `[llm]` without `base_url`, and the variable's base URL
    without a model: 7.3's two messages, and exit 0 with `--no-llm`;
  - the three `propose-llm` scripts, the three `propose` scripts and `make check`.

### S11a scan jobs
- **Goal:** `scan` reports `go` statements as job candidates (7.1), the heuristic makes a feature of
  each named job (6.4 rules 2 and 5), the model gets the named jobs too (7.3), and `propose` lists
  what each feature holds (6.4).
- **Spec:** 7.1, 6.3 (common fields, what is read), 6.4 (rules 2, 4, 5), 7.3 (what is sent).
- **Tests:** `scan-jobs/basic-named`, `scan-jobs/standard-propose`, `scan-jobs/advanced-duplicates`
  (3): `make test T=scan-jobs`. The tier 1 scripts are `make test T='scan-'` and
  `make test T='propose$$'`.
- **Needs:** nothing from the network. `apply` can't gate a job until S11b: don't change how it gates.
- **Order, each step committed with its tests:**
  1. `internal/scan/jobs.go`, new: `jobCandidates(mod *load.Module, skip func(f load.File) bool)
     []Candidate`, which walks the files as `routeCandidates` does and numbers its own ids. In
     `model.go`, `Candidate` gains `Target string` and `Anonymous bool`, and a `MarshalJSON`. In
     `doc.go`, `Candidates` is routes and jobs, sorted by id. In `printPlain` (`commands.go`), a job's
     row is `  job  <target>  <file>:<line>`.
  2. `internal/scan/propose.go`: the jobs in `ProposeHeuristic`, and `Describe(paths, jobTargets,
     toggleIDs []string) string`. Its one caller is in `runApply` (`apply.go`, the `--key` form): a job
     that is given adds its `Target` to `jobTargets`, not its empty `Path` to `paths`.
  3. `internal/propose/model.go`: `sentDoc` leaves anonymous jobs out, in a new slice as for the
     toggles. In `prompts/propose.v1.md`, "the module's route candidates and its boolean
     environment-variable toggles" becomes "the module's candidates (HTTP routes and background jobs)
     and its boolean environment-variable toggles"; nothing else in the prompt changes.
  4. `internal/cli/propose.go`: `printProposals(w io.Writer, features []scan.Feature)`, in place of the
     loop that prints a line for each feature (D-075). An id says what it is by the part before its first
     `:`, so the scan document isn't needed: `strings.Cut(id, ":")`. The exact last line is in 6.4.
- **Size:** about 170 lines of code, 90 of them in `jobs.go`, and about as many of tests. One unit test
  that exists has to change, for step 4: `TestProposeModel`'s "three invalid answers warn and use the
  heuristic" (`propose_test.go`) compares all of stdout, which gains `  GET /a` and the last line.
- **Reuse:** `fnLabel(f *load.File, node ast.Node) string` for `func` (`main.init` outside a
  function); `funcOfCall(f *load.File, call *ast.CallExpr) *types.Func`, which takes a name or a
  selector as `call.Fun`; `isGenerated(f *ast.File) bool`; `Slug(s string) string`;
  `routesPart`, `togglesPart` in `describeFeature`; in tests `loadModule(t, files map[string]string)
  *load.Module` (`routes_test.go`; its module is `example.com/x`) and `capture(t, args)`.
- **Traps:**
  - JSON: a job is `id`, `kind`, `target`, `anonymous`, `file`, `line`, `func`, with `anonymous`
    present when false; a route keeps 6.3.2's fields, `"method": ""` included, and has none of a
    job's. `MarshalJSON` on the value `Candidate` writes one struct or the other; inside it use a type
    without methods (`type route Candidate`), or it calls itself.
  - `HandlerOff` and `HandlerEnd` are the byte span of the whole `go` statement for a job: S11b wraps
    it. Say so in `model.go`, and correct its comments there: a toggle's `Kind` is `env` or `cli-flag`,
    a candidate's `route` or `job`.
  - `target` of a function or method: `<package name>.<Func>` or `<package name>.<Type>.<Method>`,
    from the `*types.Func` and its receiver's type without the `*` (`go x.Run()` through an embedded
    `*run.W` is `run.W.Run`; an interface's method has the interface's name). `f[int](x)` is an
    `*ast.IndexExpr` around the name. Anything else, a builtin too, is `types.ExprString` of the callee
    (Q34). A file without types (`f.Typed` false) gives no named jobs.
  - Anonymous: the callee is a function literal, also in parentheses (`ast.Unparen`). They are numbered
    in source order for each function of a file, counting only `go` statements, not every literal as Go
    does; the inner one of two nested ones comes second.
  - `#2` goes by target over the whole module, in file, then line order, for anonymous ones too: two
    `main` packages both have `main.main.func1`.
  - `job:` sorts before `route:`, in the document and in a feature's candidates.
  - Propose: the key is `Slug` of the target's part after its last `.` (`SendDigests` is
    `send-digests`); an empty key and anonymous jobs are left out. `describeFeature` counts routes from
    the candidates today: count routes and jobs apart.
- **First:** `TestJobsWorker`, in `internal/scan`: `load.Load` and `BuildDoc` on
  `../../../tests/fixtures/worker` in place (it writes nothing there).
- **Done when** these pass:
  - `TestJobsWorker`: the four candidates' `id`, `func` and `src[HandlerOff:HandlerEnd]`, in this
    order: `job:jobs.SendDigests`, `main.main`, `go jobs.SendDigests(ctx, 5)`;
    `job:jobs.Worker.Cleanup`, `main.main`, `go w.Cleanup(ctx)`; `job:jobs.Worker.Reports`,
    `jobs.StartReports`, `go w.Reports()`; `job:main.main.func1`, `main.main`, a text that starts with
    `go func() {`;
  - `TestJobTargets`, a table over `loadModule`: `run/run.go` has `type Runner interface{ Run() }`,
    `type W struct{}` with `func (w *W) Run() {}`, and `func Of[T any](T) {}`; `a/main.go` has
    `type s struct{ *run.W }`, two `func init() { go func() {}() }`, and a `main` with `go r.Run()` (`r`
    a `run.Runner`), `go x.Run()` (`x` an `s`), `go run.Of[int](1)`, `go h(1)` (`h` a variable),
    `func() {}()` and `go (func() { go func() {}() })()`; `b/main.go` has
    `func main() { go func() {}() }`. The ids, sorted: `job:h`, `job:main.init.func1`,
    `job:main.init.func2`, `job:main.main.func1`, `job:main.main.func1#2`, `job:main.main.func2`,
    `job:run.Of`, `job:run.Runner.Run`, `job:run.W.Run`; only the five with `.func` are anonymous;
  - `TestCandidateJSON`: `json.Marshal` of `[]Candidate{job, route}`: the job is exactly
    `{"id":"job:h","kind":"job","target":"h","anonymous":false,"file":"a.go","line":1,"func":"main.main"}`,
    the route has `"method":""` and no `"target"`;
  - `TestScanPlainJobs`, in `internal/cli`, `scan --dir` on the worker fixture (`repoRoot`,
    `apply_gate_test.go`): the row `  job  jobs.Worker.Cleanup  cmd/worker/main.go:17`;
  - `TestProposeJobs`, on a `ScanDoc` written out: jobs `main.tick` and `main.tick#2` (one target)
    give `tick` with `2 background jobs`; the job `web.admin`, the route `GET /admin/x` and the toggle
    `FEATURE_ADMIN` give `admin` with `Routes under /admin (1 route); Background job web.admin; Existing
    toggle FEATURE_ADMIN` and the candidates `job:web.admin`, `route:GET /admin/x`; an anonymous job
    gives nothing; `Describe([]string{"/a"}, []string{"main.tick"}, nil)` is `Routes under /a (1 route);
    Background job main.tick`;
  - `TestAskJobs`, in `internal/propose`, with `listServer` and `secondRolesAndUser` (`model_test.go`),
    on `testDoc()` plus `job:main.tick` and the anonymous `job:main.main.func1`: only the first is in the
    first body; a reply that names the second is sent back with
    `unknown candidate "job:main.main.func1"`; the document `Ask` was given still has all four;
  - `TestPrintProposals`, in `internal/cli`, into a `bytes.Buffer`: `admin` (`d`) with `job:web.tick`,
    `route:GET /admin/x` and `env:FEATURE_ADMIN` prints `admin  d`, `  job web.tick`, `  GET /admin/x`,
    `  toggle FEATURE_ADMIN` and the last line; no features print nothing;
  - the three `scan-jobs` scripts, the tier 1 scripts above and `make check`.

### S11b apply jobs
- **Goal:** `apply` gates a job by wrapping its `go` statement (6.5's table), with the context 6.5
  chooses, and counts jobs in its output (7.1). First, two small defects of older slices.
- **Spec:** 6.5 (the site table's job row and the context under it, "Idempotence", "Output", "A failure in
  steps 2 to 5"), 7.1's last line.
- **Tests:** `apply-jobs/basic-cleanup`, `apply-jobs/advanced-background-context` (2):
  `make test T=apply-jobs`. The tier 1 scripts are `make test T='apply$$'`, `make test T=apply-verify` and
  `make test T=adopt`.
- **Needs:** the network (both scripts `go get`). Unit tests offline.
- **Order, each step committed with its tests:**
  1. (D-072) `gitx.go`: `dirtyTree(dir string) (bool, error)` runs `git status --porcelain
     --untracked-files=normal` and reads stdout alone, since `run` mixes in stderr and a warning of git's
     then makes a clean tree dirty. `CheckApplyPreconditions` and `CheckClean` (`pr.go`) call it in place of
     their loops, and each keeps its own message for a dirty tree. When git fails, the error is
     `check working tree: ` with git's stderr, as today.
  2. (D-074) A failure in steps 2 to 5 rolls back: in `runApply` and `runAdopt`, each
     `return failf(ExitFail, ...)` from `applyManifest`'s to the one after `b.record` of `go.mod` and
     `go.sum` (seven in `apply.go`, nine in `adopt.go`) becomes
     `return rollback(dir, b, nil, ExitFail, err)`, with the same text in the error. Not the one under
     `if stopAfterStep5`: the offline tests read the files after it.
  3. `internal/rewrite/gate_job.go`, new: `func (a *adopter) gateJob(c scan.Candidate, constName string)
     ([]Edit, error)`, the edits for one job, none when it is gated for that key already. `GateFile`
     (`gate.go`) makes one `adopter{src: src, f: f, fset: fset, pkg: pkg, flags: name}` before its loop,
     calls `gateJob` for a site with `Kind` `job`, and ends as `AdoptFile` does: after `addFlagsImport`,
     `addImport(out, "context")` when `a.needContext`. The context: move the body of `adopter.context`
     (`adopt_context.go`) into `contextAt(rel string, off int, path []ast.Node) string` and have both use it.
  4. `applyGate` (`apply_gate.go`): `gated <key>: ` with `1 route`, `N routes`, `1 job`, `N jobs`, or both
     as in `1 route, 2 jobs`; a job's row is `  <file>:<line>  <target>`.
- **Size:** about 170 lines of code, 70 of them in `gate_job.go`, and about 200 of tests. No unit test that
  exists has to change.
- **Reuse:** `isEnabledCall(n ast.Node, constName string, arg ast.Expr) bool` on `adopter`; `envReadCalls`
  (`adopt.go`) walks a file with a stack of the nodes around each one; `ApplyEdits(src []byte, edits []Edit)`;
  in tests, `gateFixture`, `gateMain`, `writeModule` and `checkGolden` (`internal/rewrite/gate_test.go`), and
  `shopCopy`, `runToStep5`, `checkManifest` (`apply_gate_test.go`) and `writeModule`
  (`apply_bootstrap_test.go`) in `internal/cli`.
- **Traps:**
  - Two insertions, not one replacement: `if flags.Enabled(C, flags.K, true) {` and a newline at
    `HandlerOff`, a newline and `}` at `HandlerEnd` (`Off` equal to `End`). A route or another job can be
    inside the statement, and `ApplyEdits` refuses edits that overlap. gofmt indents the rest.
  - `path` for `contextAt` and the check below: the nodes from the file to the `*ast.GoStmt` that starts at
    `HandlerOff`. No such statement is an error.
  - Gated already: the statement is the only one in the body, not the `else`, of an `if` whose condition is
    `flags.Enabled(_, flags.K, true)` for the same key: `isEnabledCall` with the third argument, which must
    be the identifier `true`.
  - A gated file can't be scanned in a unit test: the flags package isn't there, the file doesn't
    type-check, and named jobs need types. So `TestGateJobAgain` writes its `scan.Candidate` by hand.
  - Step 5 needs nothing new: `reports` is in `internal/jobs`, which `cmd/worker` imports.
- **First:** `TestCleanTreeWithWarning`, then the fix.
- **Done when** these pass:
  - `TestCleanTreeWithWarning`, in `internal/gitx`: a `newRepo` whose `core.excludesFile` is a symbolic link
    to itself (`os.Symlink(loop, loop)` in another `t.TempDir()`): both checks give nil. Then `x` written to
    `.git/index`: both errors have `check working tree` and `index file`.
  - `TestEarlyFailureRollsBack`, in `internal/cli`: `shopCopy(t, []string{"init"})`, a file named
    `internal/flags`, then `git init`, a user's name and email as in `commitRepo` (`apply_commit_test.go`;
    CI has none), and all of it committed. `apply --key admin --candidate 'route:GET
    /admin/orders'` and then `adopt FEATURE_RECOMMENDATIONS` are each exit 1, and `git status --porcelain`
    prints nothing after each.
  - `TestGateJobCleanup`: `gateFixture` on `worker` for `cmd/worker/main.go`, key `cleanup`,
    `job:jobs.Worker.Cleanup`, then `BootstrapMain(got, flagsPath, Pkg{})`, is
    `tests/golden/worker-cleanup/cmd/worker/main.go` (`checkGolden`); and `internal/jobs/reports.go`, key
    `reports`, `job:jobs.Worker.Reports`, is `tests/golden/worker-reports/internal/jobs/reports.go`. The
    flags path is `example.com/worker/internal/flags`.
  - `TestGateJobNested`: `gateMain(t, root, "work", "example.com/m/flags")` on a module `example.com/m` with
    this `main.go`; it gates all four sites, one of them a route:
    ```go
    package main

    import "net/http"

    func tick(int) {}

    func h(w http.ResponseWriter, r *http.Request) {
    	go tick(1)
    }

    func main() {
    	go func() {
    		http.HandleFunc("GET /in", h)
    		go tick(2)
    	}()
    }
    ```
    The result, whole: an import block of `"context"`, `"example.com/m/flags"`, `"net/http"`; `go tick(1)`
    in `if flags.Enabled(r.Context(), flags.Work, true) {`; the `go func` and, inside it, `go tick(2)`, each
    in `if flags.Enabled(context.Background(), flags.Work, true) {`; the route with
    `flags.GateFunc(flags.Work, h)`.
  - `TestGateJobAgain`, a table over the text of `tests/golden/worker-cleanup/cmd/worker/main.go`, with a
    zero `Pkg` and a candidate of `Kind` `job` at `go w.Cleanup(ctx)`: key `cleanup` gives the same bytes;
    key `other` changes them, and so does `cleanup` when a second statement is in the `if`, when the
    statement is in its `else`, and when the `if` has `false` for `true`.
  - `TestApplyJobs`, in `internal/cli`, on this `main.go` (line 10 is the first `go admin()`):
    ```go
    package main

    import "net/http"

    func admin() {}

    func h(w http.ResponseWriter, r *http.Request) {}

    func main() {
    	go admin()
    	go admin()
    	http.HandleFunc("GET /admin/x", h)
    }
    ```
    After `init` and `propose --no-llm`, `runToStep5` with `--no-commit admin` prints `gated admin: 1 route,
    2 jobs`, the rows `  main.go:10  main.admin`, `  main.go:11  main.admin`, `  main.go:12  GET /admin/x`,
    `generated flags (flags.go, setup.go)` and `added flags.Setup() to main.go`. On a second copy after
    `init`, `--no-commit --key work --candidate job:main.admin` prints `gated work: 1 job`, and
    `checkManifest` has the description `Background job main.admin`.
  - both `apply-jobs` scripts, the tier 1 scripts above and `make check`.

### S12 routers
- **Goal:** first D-063's route-table defect. Then chi and gin routes from syntax (7.2), and
  `apply` gates chi routes and refuses gin ones (Q28).
- **Spec:** 7.2, 6.3.2 (the route-table rules for the defect).
- **Tests:** `routers/standard-chi-and-gin`, `routers/advanced-chi-apply` (2).
- **Needs:** the advanced script needs the network (`go get`, and `go mod tidy` fetches chi
  v5.5.0). The standard script is offline. Unit tests offline.
- **The defect first, with a unit test:** a route-table entry under a pointer element type
  (`[]*Route{{...}}`) or typed through an alias (`type R = Route`) counts (6.3.2):
  `routeTableEntry` (`internal/scan/routes.go`) takes `types.Unalias` of the literal's type, then
  a pointer's element, before its switch. The test loads a small module with types through
  `loadModule(t *testing.T, files map[string]string) *load.Module` (`routes_test.go`), as the
  route tests do.
- **Reuse:** `candidateFor(f *load.File, pattern string, handler ast.Expr, via string, node
  ast.Node, takesFunc bool) Candidate`; `constString(f *load.File, e ast.Expr) (string, bool)`;
  scan's `importNames(f *ast.File) map[string]string` for the files that import chi or gin; code in
  a new file `internal/scan/routers.go` (`routes.go` is 386 lines already).
- **Traps:**
  - Reported once (7.2). Without types, `findSyntaxRoutes` takes any `x.Handle` or
    `x.HandleFunc` as `ServeMux`'s, so chi's `r.Handle("/files/*", ...)` would come out twice
    (`route:/files/*` and `#2`); with types, chi's `Get` matches the registrar signature. Collect
    the calls the chi and gin rules match first, and have both other paths skip those call nodes.
  - Prefixes: chi's `X.Route(prefix, func(r chi.Router) {...})` nests (a stack while walking the
    literal's body); gin's `g := X.Group(prefix)` is tracked by variable name within one function,
    a group of a group adding both. Join without doubling `/`. gin's `:id` and `*path` stay.
  - `handler` is the last handler argument as `types.ExprString` prints it; `line` the call's;
    `func` the enclosing named function (`api.Router`), also inside `Route`'s function literal.
  - `takesFunc` for chi: `Handle` false (`Gate`), every other method true (`GateFunc`), Q28;
    the golden gates `stats` and `deleteItem` with `GateFunc`.
  - `apply` with a gin candidate exits 1 before any change, with Q28's message.
  - The typed path is tested offline with a stub module: a `t.TempDir()` module whose `go.mod`
    requires `github.com/go-chi/chi/v5 v5.5.0` and has `replace github.com/go-chi/chi/v5 =>
    ./chistub`, with a few lines of `Router`, `Mux`, `Get`, `Route` and `Handle` in the stub.
    `loadModule` writes its own `go.mod`, so write this one in a variant of it.
- **First:** `TestRouteTablePointerAndAlias` for the defect.
- **Done when** both `routers` scripts, the `scan-routes` scripts and `make check` pass.

### S20 the terminal look
- **Goal:** on a terminal, flagwire's lines get colour and signs, and steps show what is past and what runs
  now (section 4). A pipe gets the same bytes as before.
- **Spec:** 4 (the terminal rule). The plain lines of 6.3.4, 6.4, 6.5, 6.7 and 6.8 stay.
- **Tests:** none of its own: the scripts read pipes, and every one that passes must still pass. Comes after
  S11b, before S12, for the demo (D-075).
- **Needs:** nothing from the network. The owner looks at it on his terminal after the session.
- **The idea:** the commands go on making their plain lines. One function, `look`, turns plain lines into
  the terminal's, and only `printer` calls it, on a terminal.
- **Order, each step committed with its tests:**
  1. `internal/cli/style.go`, new, with nothing using it yet:
     - `paint(code, text string) string`: `\x1b[<code>m`, the text, `\x1b[0m`; an empty text stays empty.
     - `isTerminal(w io.Writer) bool`: `w` is an `*os.File` whose `Stat` mode has `os.ModeCharDevice`,
       `NO_COLOR` is empty and `TERM` isn't `dumb`.
     - `look(plain []string) []string`, by the rules below.
     - `type printer struct { w io.Writer; on bool; title string }`, `newPrinter(w io.Writer, title string)
       *printer` (`on` is `isTerminal(w)`), and `func (p *printer) lines(plain ...string)`: off, each line
       as it is; on, `look` of them, and before the first line it ever prints an empty line and the rule:
       `── <title> ` and `─` up to 40 columns, at least three.
  2. The commands print through it: `printPlain` (`commands.go`, title `scan`), `printProposals`
     (`propose`), `printStatus` (`status`) and the end of `runInit` (`init`) collect their lines and print
     them in one `lines` call; those three keep their signatures. `runApply` (title `apply ` and the keys)
     and `runAdopt` (`adopt`) make one printer, before the first line either can print (in `runAdopt`, a
     `skipped` line), and use it for every plain line on stdout. The other commands stay as they are.
  3. Steps: `startStep(w io.Writer, on bool, text string) func(error)` prints `→ <text>` without a newline
     and returns the function that ends it; `step(text string) func(error)` is that for `os.Stderr`. Around
     `load.Load` (`reading the module`) and `propose.Ask` (`asking <model>`) in `runPropose`, and in
     `apply_verify.go` around each `go get <module>`, `go mod tidy` and each verify command, so that `adopt`
     and `provider add` have them too. `failf` paints `flagwire:` red and `warnf` `warning:` yellow when
     stderr is a terminal, and the three warnings printed with `fmt.Fprintf` (`commands.go`, `propose.go`,
     `sync.go`) go through `warnf`.
- **`look`, line by line:**
  - A row starts with two spaces. It becomes two spaces, a dim `├─`, or `└─` when no row follows it, a space
    and its parts, which two spaces separate in the plain line: ` → ` between two parts when one of them is a
    place (`FILE:LINE`, or several with `, `), one space after a first part that is `env`, `flag`, `job` or
    `route`, ` - ` otherwise. A first word `job` is magenta, `toggle`, `env` and `flag` yellow, `route` cyan.
  - `next: A; B` becomes an empty line, `next:`, and `  → A` and `  → B`, the first three words bold.
  - `KEY  FACT  FACT`, where `KEY` has no space, becomes `● KEY: FACT - FACT`, the key bold cyan
    (`1;36`) and `default on` green.
  - A first word `gated`, `adopted`, `generated`, `added`, `verified:`, `committed`, `initialised` or
    `nothing` gets a green `✓` before the line, and the key after `gated` is bold cyan. `note:`, `skipped`,
    `unused:` and `undeclared:` get a yellow `!`.
  - Any other line (scan's three headings) is bold.
- **Size:** about 240 lines of code, 175 of them in `style.go`, and 150 of tests. No unit test that exists
  has to change.
- **Traps:**
  - A row's sign depends on the line after it: a line and all its rows go in one `lines` call. In `runApply`
    that is `report.lines`, `genLine` and `setupLines` together.
  - The key rule comes before the words: a feature can be called `gated`, and a verify command can have two
    spaces in it. Both are in `TestLook`.
  - `--json` prints no plain line, so no printer: stdout is the document alone. Steps are on stderr and stay.
  - stdout and stderr are asked apart: `flagwire propose > f` still shows the steps.
  - A step's end rewrites its line (`\r`, then `\x1b[K`), so nothing may print between the two: call it
    right after the work, before the error is looked at.
  - One code for two looks (`1;36`), not one inside the other: the first reset ends both.
- **First:** `TestLook`.
- **Done when** these pass, all in `internal/cli/style_test.go`:
  - `TestLook`: `look` of these plain lines, colours taken out with the regexp `\x1b\[[0-9;]*m`:
    ```
    admin  Routes under /admin (2 routes)
      GET /admin/orders
      POST /admin/orders/{id}/refund
    cleanup  Background job jobs.Worker.Cleanup
      job jobs.Worker.Cleanup
      toggle FEATURE_CLEANUP
    next: flagwire apply KEY puts a feature's routes or jobs behind a flag; flagwire adopt NAME turns a toggle into one
    gated admin: 1 route, 1 job
      main.go:10  main.admin
      main.go:12  GET /admin/x
    generated flags (flags.go, setup.go)
    note: no main package reaches a gated site
    beta  default on  2 uses  flagd off
    unused: a, b
    Candidates (2)
      job  main.admin  main.go:10
      env  FEATURE_X  boolean  main.go:9
    Flags in use (1)
      flagwire:admin  boolean  a.go:3, b.go:4
    gated  Routes under /gated (1 route)
    verified: go  vet ./...
    ```
    is, whole:
    ```
    ● admin: Routes under /admin (2 routes)
      ├─ GET /admin/orders
      └─ POST /admin/orders/{id}/refund
    ● cleanup: Background job jobs.Worker.Cleanup
      ├─ job jobs.Worker.Cleanup
      └─ toggle FEATURE_CLEANUP

    next:
      → flagwire apply KEY puts a feature's routes or jobs behind a flag
      → flagwire adopt NAME turns a toggle into one
    ✓ gated admin: 1 route, 1 job
      ├─ main.go:10 → main.admin
      └─ main.go:12 → GET /admin/x
    ✓ generated flags (flags.go, setup.go)
    ! note: no main package reaches a gated site
    ● beta: default on - 2 uses - flagd off
    ! unused: a, b
    Candidates (2)
      ├─ job main.admin → main.go:10
      └─ env FEATURE_X - boolean → main.go:9
    Flags in use (1)
      └─ flagwire:admin - boolean → a.go:3, b.go:4
    ● gated: Routes under /gated (1 route)
    ✓ verified: go  vet ./...
    ```
    and with the colours it has each of these (`\x1b` is the escape character, as in a Go string):
    ```
    ● \x1b[1;36madmin\x1b[0m: Routes
    \x1b[32m✓\x1b[0m gated \x1b[1;36madmin\x1b[0m: 1 route, 1 job
    \x1b[35mjob\x1b[0m jobs.Worker.Cleanup
    \x1b[33mtoggle\x1b[0m FEATURE_CLEANUP
    \x1b[33m!\x1b[0m unused: a, b
    → \x1b[1mflagwire apply KEY\x1b[0m puts
    \x1b[32mdefault on\x1b[0m - 2 uses
    \x1b[1mCandidates (2)\x1b[0m
    ```
    `paint("1", "")` is empty.
  - `TestPrinter`, into a `bytes.Buffer`: from `newPrinter`, two lines come out as they are. With `on: true`
    and the title `apply admin`, two `lines` calls give one rule, `── apply admin ` and 25 `─`, above the
    first; a title of 60 letters is followed by a space and three `─`.
  - `TestIsTerminal`: a pipe (`os.Pipe`) and a `bytes.Buffer` aren't one. `os.DevNull`, opened for writing, is
    a character device: true with `NO_COLOR` empty and `TERM` `xterm`, false with `NO_COLOR` `1`, false with
    `TERM` `dumb` (`t.Setenv`).
  - `TestStep`: `startStep` into a buffer with `go vet ./...`, ended with nil, is `→ go vet ./...`, `\r\x1b[K`,
    `✓ go vet ./...` and a newline, without a time; with an error, `✗` for `✓`; with `on` false, nothing.
  - every script that passes, and `make check`. The last commit has the row that `make score` adds to
    `docs/metrics/score.csv`, with the session file and `docs/STATUS.md`.

S13's prompt (`internal/propose/prompts/propose.v1.md`) is written by the agent and reviewed by the
owner; the tests check the request and the validation, not the prompt's wording.

## Tier 3 (only if tier 2 is done early)

`cleanup` and `issues` (spec 11). Their scripts are drafts; before work starts they are reviewed,
changed if needed, and locked like the others.

## After the course

TypeScript and Next.js targets, Vercel Flags and environment variables, other platforms, a
dashboard (spec section 2).
