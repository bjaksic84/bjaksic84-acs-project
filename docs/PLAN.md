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
| 14 Dec to Sun 3 Jan | **Sprint 2: tier 2**, in the priority order below. Sprint review Mon 21 Dec |
| Mon 4 Jan | Exam (not about the project) |
| 5 to 10 Jan | Glas demo, report, freeze. No new features after Thu 7 Jan |
| Mon 11 Jan | Demo Day (10 minutes); report and code due |

Targets for each week of Sprint 1: S0 to S2 by Sun 22 Nov; S3 to S5 by Sun 29 Nov; S6 to S8 by
Sun 6 Dec; S9, S10 and catch-up by Sun 13 Dec.

**Tier 2 priority** (the demo needs the first four): S16 provider, S17 flagd, S18 deploy, S19
Glas; then S15 pr and S14 auth; then S13 propose-llm; then S11 jobs and S12 routers. If time runs
short, cut from the end of this list.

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

| Slice | Goal | Spec | Tests |
|---|---|---|---|
| S11 Jobs | `go` statements as candidates; gate them | 7.1 | `scan-jobs` (3), `apply-jobs` (2) |
| S12 Routers | chi and gin routes; gate chi | 7.2 | `routers` (2) |
| S13 propose with a model | OpenAI-compatible call, validation, retries, fallback | 7.3 | `propose-llm` (3) |
| S14 auth | device flow, token from stdin or `gh`, storage | 7.4 | `auth` (3) |
| S15 pr | push the branch, open the pull request with the table | 7.5 | `pr` (3) |
| S16 provider | `provider add ofrep`, `setup_ofrep.go` | 7.6, 8.3 | `provider` (1) |
| S17 flagd | `sync flagd`, `toggle`, the Kubernetes ConfigMap | 7.7, 6.8 | `flagd` (4) |
| S18 deploy | Compose and Kubernetes snippets | 7.8 | `deploy` (2) |
| S19 Glas | the whole flow on Glas v0.1.0, and the demo | all | `e2e-glas` (2), UX tests U13 to U15 |

**S16 first carries Q20** (D-060), with a unit test for each command, before `provider add`: a
`flagwire.toml` that doesn't parse, or gives a key the wrong type, fails every command that reads
it with exit 1 and `flagwire: flagwire.toml: <the parser's message>` (5.1). Today `scan` and
`propose` drop `config.Load`'s error (`scan.flagsPackageRel`, `cli.modelConfigured`), so scan
stops seeing flagwire's flags package and propose ignores `[llm]` without a word, and `apply`
and `status` say `parse flagwire.toml: ...`.

**S17 carries D-064's two `status` defects**, each with a unit test, before the `flagd` field it
adds to `status` (6.8): `undeclared` lists only keys checked through `flagwire` or `openfeature`
(`statusUses` in `internal/cli/status.go` records every key before it filters by SDK, and
`TestStatusUses` asserts that for a LaunchDarkly and an Unleash key: change that assertion); and the
plain line gives a non-boolean default as one line of compact JSON (`json.Compact`), where an
object default spread over lines in `flags.json` now prints over several.

**S12 carries D-063's route-table defect**, with a unit test, before the chi and gin scripts: a
route-table entry under a pointer element type (`[]*Route{{...}}`) or typed through an alias
(`type R = Route`) counts, as 6.3.2 says; `routeTableEntry` takes `types.Unalias` of the literal's
type, then a pointer's element.

S13's prompt (`prompts/propose.v1.md`) is written by the agent and reviewed by the owner; the
tests check the request and the validation, not the prompt's wording.

## Tier 3 (only if tier 2 is done early)

`cleanup` and `issues` (spec 11). Their scripts are drafts; before work starts they are reviewed,
changed if needed, and locked like the others.

## After the course

TypeScript and Next.js targets, Vercel Flags and environment variables, other platforms, a
dashboard (spec section 2).
