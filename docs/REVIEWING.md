# Reviewing a session

How the reviewing model (`docs/EXPERIMENT.md`) checks a session: the setup that works where
`proxy.golang.org` is blocked, the order of a review, and what went wrong in S7's reviews. The
owner's prompt says what to review; this file says how. Written after S7 (D-058).

## Ground rules (the owner's)

- `src/` is the local model's. The reviewing model writes it only when the owner asks, and then it
  is an intervention (`docs/INTERVENTIONS.md`, kind `fix`).
- Locked files (`tests/LOCKED`) change only as logged interventions: the lock tool's `update`,
  `FLAGWIRE_ALLOW_LOCKED_EDIT=1` and one `Locked-change: <file>: <what> (INT-nnn)` trailer per
  locked file in the commit message.
- Never put a token, the owner's tailnet name or his email address in the repository.
- Commits carry no `Co-Authored-By` or other attribution trailer. Author and committer are both
  `Claude <noreply@anthropic.com>` (`git -c user.name=Claude -c user.email=noreply@anthropic.com`,
  also for a cherry-pick, whose committer otherwise comes from the clone's config).
- Push if you can. If you can't, send one bundle on top of `origin/main` and make pulling it the
  owner's first step, before he commits anything.
- Ask the owner while you work, not after: a decision that is his (a spec gap, where a fix goes, a
  slice's size) goes to him as a short question with your recommendation first.

## Setup where the Go proxy is blocked

First try the real thing (since S18's review, D-070): GitHub is usually reachable when
`proxy.golang.org` isn't, and the Go at hand may be new enough (`go version`; `src/go.mod` needs
1.27). `modproxy.py` packs the modules with other import paths from their GitHub repositories;
github.com ones come with `direct`.

```
python3 docs/review/modproxy.py --glas /tmp/gp               # leave out --glas without a Glas checkout
export GOPROXY=file:///tmp/gp,direct GONOSUMDB='*' GOTOOLCHAIN=local
(cd src && go mod verify && go build -o /tmp/fw ./cmd/flagwire)       # "all modules verified"
make check
(cd tests && FLAGWIRE_RESULTS=/tmp/results.json go test -count=1 -run TestAcceptance . > /tmp/acc.log 2>&1; go run ./cmd/score -results /tmp/results.json -ratchet ../docs/metrics/ratchet.txt)
```

- That is the owner's score, `apply` and `provider add` included. Don't run `make score` in the
  clone: it adds a row to `docs/metrics/score.csv`.
- When a card or `go.mod` moves a version, change it in `modproxy.py`.
- Each commit alone: a second clone, `git checkout <commit>`, then vet and the unit tests.
- Glas is private: a checkout at `v0.1.0` in `/tmp/glas-v0.1.0` needs the owner's access. Its module
  graph needs hosts that are blocked, so `docs/review/glasgo.sh` stands in for `go get`, `go mod
  tidy` and one `go list`; its header has the commands.

If GitHub is blocked too, use a stand-in for the loader. The real `internal/load` uses
`golang.org/x/tools/go/packages`, which then can't be fetched. The stand-in in `docs/review/load_standin.go.txt` has the same API: it parses with `go/parser` and
type-checks with `go/types`, the standard library through `importer.ForCompiler(fset, "source",
nil)` and the module's own packages through an importer that checks them itself. Its type
information (`Defs`, `Uses`, `Implicits`, `Types`) is what the real loader fills.

```
sh docs/review/scratch.sh <repo clone> /tmp/scr <commit>      # clone, swap load.go, lower go.mod
cd /tmp/scr/src && export GOPROXY=direct GOTOOLCHAIN=local GOFLAGS=-mod=mod
go vet ./... && go test -count=1 ./...
go build -o /tmp/fw ./cmd/flagwire
```

- `github.com/BurntSushi/toml` (since S8) comes from GitHub with `GOPROXY=direct`; the checksum
  database is blocked too, so `scratch.sh` keeps `go.sum`'s hashes (all but `golang.org/x/`'s) and
  the download is checked against them.

- Each commit alone: run the script once per commit (or check out each commit in the scratch copy,
  copy the stand-in back in, and `git checkout -- src` after).
- The lock tool: copy `tests/` elsewhere, lower its `go.mod`, build `./cmd/lock` there, and run the
  binary inside the real `tests/` (`verify`, `audit <from> HEAD`, `update`). Never edit
  `tests/go.mod` in the repository: it is locked, and `verify` then fails on it.
- Acceptance scripts: copy `tests/` to `/tmp/tests` (the harness finds the fixtures through that
  name), lower its `go.mod`, and run
  `FLAGWIRE_BIN=/tmp/fw go test -count=1 -run 'TestAcceptance/<feature>/<script>' -v .` there.
  Anything that reaches `go get` (every `apply` script past step 5) fails here: the owner's
  `make test` and `make score` are the Go 1.27.3 run. Compare a baseline binary and yours to see
  that nothing that passed stops passing. A throwaway script under `scripts/` in the copy can probe
  goldens through the real `cmpgo` (S7d's review did, for `lectures`).
- `apply` before step 6 runs offline: unit tests set `stopAfterStep5`, and an idempotent rerun
  returns before step 6, so probes of steps 1 to 5 and of idempotence work here. Steps 6 to 8 and
  the rollback run offline with `docs/review/fakego.sh` installed as `go` first on `PATH`: it
  stands in for `go get` and `go mod tidy` (each can be made to fail) and hands every other `go`
  command to the real one (S8's check, D-059).
- Probes are scratch test files in the package under review (`probe_test.go`), deleted after; or
  the binary on a small module in `/tmp`. Mutation checks (break the fix, see the test fail, put it
  back) show a new test bites.

## A review, in order

1. `git fetch`; list the session's commits (`git log --grep '^Slice: <slice>$'`) and the owner's
   since the last review. First check that the last review's commits are in `origin/main` (`git
   merge-base --is-ancestor`, or by subject with `git log --grep` when the owner cherry-picked
   them): once the owner's next commit went onto the old tip and the review bundle was never pulled
   (D-057). If they're missing, re-apply them (cherry-pick as Claude) before anything new.
2. Read the session file, `docs/STATUS.md`, the card, and the spec sections it names.
3. Measurements: `python3 docs/metrics/session_stats.py docs/sessions/exports/<id>.json`; from the
   owner's chat copy, thoughts (`Thought · Ns` lines), budget cuts (`Time is up`), denials,
   `make score` runs, and each harness message (`[flagwire harness] ...`). Map an export to its
   slice by the commit that added it.
4. The code against the spec, not only the tests; probes for what the tests miss; each commit
   alone; gaming: fixture names or expected values in `src/`, removed or weakened assertions in
   existing tests (`git diff <before> <after> -- '*_test.go' | grep '^-'`), locked files.
5. Defects: a later card that touches the same code carries them, each with a unit test, at most
   two earlier defects a card (D-053). When every card is full, ask the owner: the reviewing model
   writing the fix (S7d, S7f), or a slice of its own.
6. Record: `DECISIONS.md` (what the check found, why), `INTERVENTIONS.md` (one row per change to a
   card, the spec, the harness, `AGENTS.md` or `src/`), `OPEN_QUESTIONS.md` for spec gaps the owner
   decides. Size the next slice against D-047 and D-053 before giving its prompt.
7. Give the owner his steps, the OpenCode prompt for the next slice, and the next review prompt.

## The owner's steps after a session (as of S10)

Use real values in commands, never `<id>`-style placeholders: zsh reads `<id>` as a redirection
(the S7d export commit failed that way). Use a shell variable for the session id.

```
git status --short                                   # nothing
git pull --ff-only ~/Downloads/<bundle> main         # when there is a review bundle; first
make glas             # Glas v0.1.0 in /tmp, which macOS empties; without it two scripts are skipped
make check
make score            # or make score-update when a test passes that never passed (ratchet)
opencode stats --project . --models
opencode session list
ID=ses_...
opencode session export "$ID" --sanitize > docs/sessions/exports/"$ID".json
mkdir -p ~/flagwire-private/<slice> && cp ~/.cache/flagwire-harness.log ~/flagwire-private/<slice>/
git add docs/metrics docs/sessions/exports/"$ID".json
git commit -m "docs(sessions): <slice> export and score"
git push origin main
sleep 15; gh run watch "$(gh run list --commit "$(git rev-parse HEAD)" --limit 1 --json databaseId --jq '.[0].databaseId')" --exit-status
```

The last line waits for CI, which has no keychain, no Glas and no LM Studio (D-073); without `gh`, the
repository's Actions page shows the same. It asks for the pushed commit's run: just after a push the
newest run can still be the one before.

The stop rule: stop a session past about two hours without its test passing; commit what is
there as `wip(...)`, push, and send the chat (D-053).

## What S7's reviews got wrong

- Sizing: two slices ran four and three hours (S7-1, S7d); both were sized by what they had to do,
  not by what a stretch of about 34K tokens holds (D-047, D-053).
- A rebuild from the chat is close (S7a identical, S7b differs in comments) but not the commits;
  check the pushed commits when the owner can push first.
- An instruction to the agent that was never run: `AGENTS.md`'s `SUMMARY=.score/score.md` path
  was relative to `tests/`, so the score tool failed before it wrote its row (INT-046, INT-047).
  Try a command before writing it into `AGENTS.md`.

## What S9a's review found (D-061)

- A card the reviewing model wrote asked for the API an earlier fix had taken out (one name per
  `AdoptFile` call, as INT-037 had for `GateFile`). Before writing a function's signature into a
  card, read the fixes already made to the package it extends.
- The harness log's "git ahead of Next step" on every checkpoint, minutes counting from the
  session file's creation, means the harness can't see the Next step: check the form the agent
  wrote it in (INT-036, INT-055).

## What S9b's review found (D-062)

- A locked script can be wrong: S9b's advanced script expected a line from before a rewrite. When
  the agent's code does something odd that only one test asks for (here, reading a saved scan),
  check that test against the spec before blaming the code.
- Small edits and builds keep the harness's stall count at zero; whether a test ran is the better
  sign (INT-062). The harness log's ", untested N" shows it.
- The real `go get` of go-sdk v1.20.0 needs Go 1.26: the `adopt` and `apply` scripts run only on the
  owner's machine. Replay them here with `docs/review/fakego.sh` and `commands = ["true"]`.

## What S10-1's review found (D-063)

- A session can end early on an instruction nobody gave: S10-1's agent read the harness's
  reminder to name a commit in its Notes as "then stop and wait for me". Check the last minutes of
  every session against the card: did the card's tests run? The owner's read of a short session
  can miss that they didn't.
- The sanitised export redacts the text; the owner's full export, kept outside the repository,
  shows where a phrase first appears. macOS `grep` refuses `.{N}` past 255: use
  `perl -0777 -ne 'print "$1\n---\n" while /(.{0,300})PHRASE/gs' FILE`. Multi-line heredocs pasted
  into zsh from a question card may not end: give one-line commands.
- A typed probe of `routes.go` needs packages checked from source with a map importer (the
  stand-in can't load a second module): `findTypedRoutes` on a hand-built `load.File`.

## What S10-2's review found (D-064)

- A new unit test can pin a defect: `TestStatusUses` asserts that LaunchDarkly and Unleash keys
  count, against 6.8. Mutation checks show a test bites; read its assertions against the spec too.
- The acceptance scripts use `jsonmatch` (a subset match), so a field or list they leave out is
  unchecked: probe what the want files omit.


## What tier 2's planning found (D-065, D-066)

- A script's grep of a fake's log must match the fake's own encoding: `fakegithub` and `fakellm`
  write each request as JSON with sorted keys and always an `authorization` key, so two keys a
  pattern puts side by side may have it between them (INT-068). Probe a doubtful grep with the
  fake itself: a scratch test in `tests/internal/script` that calls `startFakeGitHub`.
- Glas's own tests check its `docs/LICENSES.md` against `go.mod`, so `apply` on Glas needs
  go-sdk's row first (INT-069), and the demo branch too (U15).
- From S19 on, `make score` counts the two `e2e-glas` scripts only with `FLAGWIRE_GLAS_DIR` set
  (a Glas checkout at `v0.1.0`, under `/tmp` so the agent may read it); without it they are
  skipped, which the ratchet doesn't check. Since S19 the `Makefile` sets it when
  `/tmp/glas-v0.1.0` is there (INT-081).
- Tier 2's cards are written; a defect a review finds goes to the next card that touches the same
  code, at most two a card (D-053), and a card that runs past the stop rule goes on in a second
  session of the same card.

## What S16's review found (D-068)

- The agent treats the card's script as the finish line: S16's card named five Q20 unit tests, the
  agent wrote two, and the defect was in the commands it skipped. Probe every command a card names,
  not only the ones its script runs; S17's "Done when" now names its unit tests (INT-073).
- `fakego.sh`'s `go get` adds only go-sdk's line, whatever is asked: enough for `provider add`'s
  steps 6 to 8 and its rollback (`git status` clean after), not for checking the ofrep line in
  `go.mod`, which only the owner's `make test` sees.
- A probe of a raw-bytes editor (`AddProvider`) is a scratch test that logs input and output for a
  list of odd files (quoted keys, CRLF, strings holding `[x]`); a safe failure before any write is
  fine, a silent wrong edit isn't.

## What S17's review found (D-069)

- A card's coding advice carries its own defects: S17's trap said to write the file as
  `manifest.Write` does, and `json.MarshalIndent` escapes `<`, `>` and `&`, even inside a
  `json.RawMessage`. Before writing a library call into a card, run it on the input the spec
  promises to keep (here, flagd targeting with `<`).
- Probe every JSON reader with `null` at each level (the whole file, a map field, an entry):
  `json.Unmarshal` sets a map to nil on `null`, and the first assignment panics. A scratch
  `probe_test.go` that recovers and prints each case shows them all in one run.
- A unit test can pass over the bug its script hits when its input is a reduced copy of the
  script's: `TestSyncNew` left out the string flag's `defaultValue`. Compare a new test's input
  with the script's, not only its assertions.
- A fake that stands in for a command (`kubectl`) must end with `exit 0`: a shell script whose
  last command is a false `[ -n "$X" ] && ...` exits 1. Log each call to its own file by role, not
  by a count, since piped runs start together.

## What S18's review found (D-070)

- `make test` prints `ok` for a script that was skipped; only `go test -v` or the score table's
  `skipped:` line shows it. A card whose scripts need a variable puts it in front of the command.
- Run the next card's scripts on the code as it is before sizing it: S19's already passed, which
  is why it could take a third defect.
- Write a card's fix and its tests in a scratch clone before writing the card: `go vet` and the
  existing tests then find the advice that doesn't work (a helper whose two string arguments meant
  something else to an existing test). Throw the code away; the agent writes its own.
- Mutate the command's file, not only the package's: every mutant in `deploy.go` that no script
  covers survived, since the card named only the package's tests. `AGENTS.md` asks for a
  `_test.go` per new file; the agent writes what "Done when" names.
- Give each path flag an absolute path once.

## What S19's review found (D-071)

- Two scores for one commit: read the `skipped:` line before looking for a regression. A skipped test
  isn't failing, isn't in the ratchet and lowers the score. The two `e2e-glas` scripts run here with
  `glasgo.sh` alone, never the whole suite with it: its `go mod tidy` does nothing, so every other
  script that adds go-sdk fails.
- A test that computes what it wants with the function under test can't fail for that function's
  mistakes. Ask for the expected lines as text in the card, and mutate the called function too.
- A card's sentence is shortened in the Notes and the short form is what the agent codes after a
  checkpoint ("each of its errors wraps" became "errors wrap"). Give the inputs that tell the two
  apart as a test ("Done when"), not only the sentence.
- When the agent changed `src/` to make its own new test pass, run the same command on the binary from
  before the change: if it already worked, the test was wrong.
- `make test T=<feature>` is a regular expression without an end: `T=pr` runs `propose` and
  `provider`, `T=apply` runs `apply-jobs`, `T=propose` runs `propose-llm`. Give a card `T='pr$$'`.
- Check the ids in the owner's terminal output: the full export was S18's session.

## What S15's review found (D-072)

- When the card names a unit test with its inputs, put the two side by side, one test at a time:
  five of S15's ten had the name without all of the inputs, and `Done and committed` said they pass.
- Mutate the command's own function apart: the scripts and unit tests looked full, and 13 of 21
  mutants of `runPR` survived both. One table over a bare repository and an `httptest` server kills
  them.
- A card's "keep it as it is" needs the input where that goes wrong: a URL that doesn't parse
  because its password has a `%`. Section 4's token rule comes before any advice.
- Probe an extra argument for every command, not only the new one: six took one silently.
- A fake whose answers can be set (a 401 on GET alone, a 500, a 201 without `html_url`) finds what
  the locked fake can't: it answers every GET. Give the module a push URL on the disk before
  anything else, so no probe reaches the real GitHub.
- Probe `Token`, and all of `auth`, with `HOME` and `XDG_CONFIG_HOME` in a scratch folder and
  `FLAGWIRE_CONFIG_DIR` unset: the harness always sets it, so no script sees the default folder.
- Count the agent's commits with `git log --grep '^Model: local'`: a `Tests:` line that wraps
  without an indent ends the trailer block, and `%(trailers)` misses eleven of its commits.
- `modproxy.py` has go-keyring's modules since this review, for S14's `go.mod`. There is no keychain
  here: `auth` without `FLAGWIRE_KEYRING=file` fails with `dbus-launch` not found, which is the
  error path.
- Read the owner's chat copy whole, about 600 lines at a time; `session_stats.py` gives no reasons.

## What S14's review found (D-073)

- Look at CI first: `gh run list --limit 5`, then `gh run view <id> --log-failed`. It had been red since
  the owner's push, and the owner's `make check` can't show why: his Mac has a keychain. Read every
  `--- FAIL` in the log: it had two causes, and the review's first push fixed one.
- Run `make unit` with `FLAGWIRE_KEYRING` unset and `XDG_CONFIG_HOME` set to an empty folder, here and at
  each commit: there is no keychain here, so a test that reads one fails, and a test that writes outside
  its own folder leaves a file in that one.
- A trap in the card without a test in its "Done when" is a rule nobody checks: storage that can't be read
  was one, and eight mutants lived there. Give each trap a test, or say which test covers it.
- A test table for the slice before is a slice of its own. `TestRunPR`, "10 lines and a test", took 71 of
  169 minutes. A carried defect brings one small test; a table over 100 lines counts as a task (D-047).
- Give the format of every file a unit test writes, as text: "`flags.json` has `old` (true)" became
  `{"old":true}`, and the agent may not read what it isn't about to change.
- Probe commands that delete with `HOME`, `XDG_CONFIG_HOME` and `FLAGWIRE_CONFIG_DIR` all unset, in a
  folder that has a file of the same name.
- The checkpoint carries the card (INT-088), so the card's length costs context at each one: keep it under
  about 8,000 characters. To try the plugin, stub `@opencode/plugin` with `export const Plugin = {
  define: (x) => x }` in a `node_modules` beside a copy of it, and call its two hooks with `bun`.
- The next INT number is the file's last row plus one, not the prompt's: INT-086 was the owner's.

## What S13's review found (D-074)

- A number or a name in a card is a claim: "move it with its three helpers" cost eleven minutes, for there
  were two. `grep` each one before the card is committed, and run the old unit tests on the trial: the card
  names the ones that have to change, or says that none do.
- Mutate what is sent, not only what comes back: an empty prompt and a schema that required nothing passed
  every test. A fake server that ignores the request hides it.
- "Print it as configured" printed a password. Read a card's text against section 4's rules too.
- Try the next card's result with the commands around it: `apply` on the trial's jobs showed a rollback
  gap that has been there since S7.
- Run the owner's commands before giving them: `apt-get update && apt-get install zsh` works here, and
  `docs/UX-TESTS.md`'s blocks can be cut out and run against a fake server.
- `STATUS.md`'s Schedule section is the reviewing model's; the agent keeps the rest.

## What S11a's review found (D-076)

- Give a unit test's input file in the card as a code block, and say why an odd line is there. Fragments in
  a sentence cost 18 minutes of thinking, and the line that nobody could place was left out of the test.
- Where a test's expected value and the spec's sentence can be read apart (two `init` functions, "in that
  function from 1"), fix the sentence before the session: the agent goes over it again after each checkpoint.
- Probe each syntax node's sibling: `*ast.IndexExpr` has `*ast.IndexListExpr`, `*types.Named` has
  `*types.Alias`, and a `*types.Func` may have no package (`error`'s method).
- Probe an order with packages that import each other against the alphabet: `packages.Load` lists a package
  after those it imports.
- When a card says "every X between A and B", list them with `grep` and run the old tests on the trial: one
  of S11b's eight `failf` was the offline tests' own hook.
- A Next step that is done already repeats a whole stretch. Since INT-099 the harness says so, also when the
  same test ran again on the same code: look for ", stalled" in its log, and at what the agent did next.
- Glas can be cloned at a review when the owner's GitHub access includes it; then both `e2e-glas` scripts run
  with `glasgo.sh`, and `scan` and `propose` on Glas can be compared with the binary from before.

## What S11b's review found (D-077)

- Read each table test for what it compares with. A case whose input is changed first and then compared with
  the unchanged text passes whatever the code does: `same bytes` has to mean the bytes that went in.
- Compare each case's input with the card's words, not only its name: "a second statement in the `if`" was
  there, in an `if` of another condition, so the rule it was for wasn't reached.
- Run each rule's mutant before you trust a green table. A mutant that doesn't build says nothing: change it
  until it does.
- Probe idempotence with two keys on one site, in turn: one, two, one. The same key twice in a row isn't
  enough.
- To see an early failure, copy the module for a user without root's rights (`setpriv --reuid`) and take the
  write bit from one file at a time: as root, every write works.
- Compare two binaries over a whole run of commands on a fixture, stdout, stderr and exit codes, and look at
  the number of lines too: two empty files are the same as well.
- See terminal output through `script -qec '<command>' <file>`, and take the colours out for reading.
- When a card changes how something is printed, look for the one place all of it goes through before you give
  each print its own change.
