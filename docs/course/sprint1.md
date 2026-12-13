# Sprint 1: written deliverable (checkpoint, Mon 14 Dec)

**flagwire**, Agentic Computer Science, UL FRI 2026/27. Bojan Jakšić.
Repository: https://github.com/bjaksic84/bjaksic84-acs-project. The Moodle milestone
(`milestone.md`) is a short version of this; the talk is `checkpoint.md`. Every number comes from
the repository: `docs/metrics/score.csv`, `docs/INTERVENTIONS.md`, the session files in
`docs/sessions/` (their Measurements come from the OpenCode exports) and `docs/DECISIONS.md`.

## 1. The sprint's goal, and what came of it

Sprint 1 (16 Nov to 13 Dec) was to build tier 1: goal G1 in the README, all 31 tier 1 acceptance
tests. **Done on 12 Dec: 31 of 31, and 31 of the 56 locked tests overall.** Tier 2's 25 tests are
Sprint 2's.

What flagwire does now, all of it written by the local model (Qwen3.8 27B, IQ3_S, in LM Studio on
one 16 GB GPU, through OpenCode), on any Go module:

| Command | What it does | Tests | Slices |
|---|---|---|---|
| `init` | writes `flagwire.toml`, the `flags.json` manifest, `.flagwire/` | 3/3 | S1 |
| `scan` | finds env toggles, HTTP routes (mux, registrars, route tables) and flag-SDK calls, with type information | 9/9 | S2, S3, S4 |
| `propose --no-llm` | groups the findings into named features | 3/3 | S5 |
| `apply` | gates a feature's routes behind a generated flags package by editing the syntax tree, adds `flags.Setup()` to `main`, runs `go get`, the build and the tests, commits on a branch, rolls everything back on failure; idempotent, `--json` | 8/8 | S6, S7a to S7g, S8 |
| `adopt` | turns `FEATURE_X == "true"` reads into flag checks with the old value as the fallback | 3/3 | S9a, S9b |
| `status` | compares the manifest with the flags the code checks; `--check` fails on drift | 2/2 | S10 |
| `version`, `help`, errors and exit codes | | 3/3 | S0 |

`src/` is 11,763 lines of Go, 5,762 of them unit tests.

## 2. How the work ran

- **Before any code**, Claude Opus 5.5 wrote the specification, the plan and the locked acceptance
  suite (fixture apps, golden files, three levels per feature). The coding agent can't change them:
  hashes, a commit hook, CI and the harness's permissions enforce it.
- **One slice per session**, each started fresh with the same prompt ("Work on slice S8 from
  docs/PLAN.md. Follow AGENTS.md."). The agent keeps a session file with its Notes, commits when a
  test passes, and ends with `make score`.
- **After each session**, the owner exports it and the reviewing model checks it: the code against
  the spec (not only the tests), probes for what the tests miss, every commit on its own, signs of
  gaming. Defects go to a later card (at most two per card), and the next card is sized and written.
  Every change by someone other than the agent is a logged intervention.

The score after each session (of 56):

| S0 | S1 | S2 | S3 | S4 | S5 | S6 | S7-1 | S7a | S7b | S7c | S7d | S7e | S7f | S7g | S8 | S9a | S9b | S10-1 | S10-2 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 3 | 6 | 9 | 12 | 15 | 18 | 18 | 18 | 19 | 19 | 19 | 19 | 20 | 23 | 24 | 26 | 26 | 29 | 29 | 31 |

## 3. What it cost

| | Total | Per session |
|---|---|---|
| Sessions | 20 (plus 2 discarded S3 starts of about 3 hours each, and one discarded 6-minute S5 start) | |
| Agent time | 1,830 minutes (30.5 hours) | 17 to 283 minutes, median 54 |
| Generated tokens | 2.27 million, 67% of them reasoning | |
| Prompt tokens processed | 103 million (the whole context is re-sent at every step) | |
| Generation speed | 27.7 tok/s, the median of the sessions' medians, falling in a straight line from about 30 at 15K of context to 26 at 48K | |
| Tool calls | 3,759 | 56 to 501 |
| Checkpoints (compactions) | 129, one every 11 to 29 minutes | |
| Money | none: local model | |

## 4. Interventions

67 in all, each with who, the kind and the failure it answered (`docs/INTERVENTIONS.md`):

| | `locked` | `fix` | `unstick` | `env` | `correct` | `scope` | All |
|---|---|---|---|---|---|---|---|
| Reviewing model | 40 | 6 | | | | | 46 |
| Owner | | | 11 | 6 | 2 | 2 | 21 |

- **By failure:** `context` 22, `spec-miss` 14, `loop` 13, `logic` 7, `env` 7, `tooling` 3, none 1.
  The model's commonest trouble was losing track of what it had read after a checkpoint, not
  writing wrong Go.
- **When:** 16 during a session, 51 between sessions. The 40 `locked` changes are the reviewing
  model teaching the set-up: the agent's instructions, the harness, the cards, the spec (and once
  a wrong test).
- **Who wrote `src/`:** the local model wrote 56 of the 63 commits that change it (89%, against
  goal G5's 80%). The reviewing model's six `fix` commits, each at the owner's request, added 1,875
  of the 13,342 lines added (14%).

## 5. The finding: fit every step to the window

With a 64K context and checkpoints at about 49K, the model has about 34K tokens between two
checkpoints for reading, thinking and writing. It finishes a slice on its own when each step fits
in that, and three things decided whether it did.

**Load and inference settings.** Each was changed after a measured failure (`docs/STACK.md`):

| Setting | Value | Why |
|---|---|---|
| Context | 64K | at 32K a session would compact after a few rounds (D-013) |
| KV cache | K and V at Q8_0, on the GPU, Flash Attention, full offload | a 16-bit cache spilled 2 to 3 GB into shared memory and long prompts ran at 20 tok/s instead of 30 (D-016) |
| Output cap | 16,384 tokens | ten responses were cut off at 8,192, one in the middle of a file (D-024) |
| Reasoning effort | `low` (the chat template's default is `xhigh`) | at `xhigh` one 9 min 45 s thought repeated a paragraph 13 times, re-checking one sorting question (D-026) |
| Sampling | Qwen's thinking-mode values (temperature 1.0, top K 20, top P 0.95) | at temperature 0.1 the model looped word for word (D-031) |
| Reasoning budget | 4,096 tokens, then a message that asks for one action | 5- to 10-minute thoughts of 7K to 15K tokens filled a stretch on their own (D-032, D-046) |
| Earlier reasoning | kept in the prompt | dropping it changed earlier messages, broke LM Studio's prompt reuse, and S3 waited 77 of 147 minutes for first tokens (D-037) |

Before these, two starts of S3 wrote no code in about six hours. After them, every session wrote
and committed code, and the speed held at about 28 tok/s in every one.

**A harness that remembers for the model.** OpenCode's own summary told the model it could
re-read the files, so after each compaction it did, and compacted again before writing anything
(D-027). An OpenCode plugin (`.opencode/plugins/flagwire-harness.ts`) builds each checkpoint from
the agent's Notes instead, cut to 6,000 characters but always with "Done and committed" and "Next
step"; says when git is ahead of the Notes; counts stretches that changed nothing, or ran no test,
and acts after a few in a row; and reminds the agent to build unbuilt code and name its commits.
`AGENTS.md` tells the agent how small its context is: a step of at most about 150 lines, a
skeleton that compiles first, a build after every edit, files under 300 lines. The owner stepped
into a session 12 times in the first 8 sessions and the 3 discarded starts, and 4 times in the 12
sessions after these rules came in (S7a on).

**Slices sized by what one stretch holds.** The four sessions whose card was sized by the feature
(S2, S7-1, S7d, S9b) took 926 of the 1,830 minutes (51%), needed 5 of the 6 times the owner had
to stop or correct the agent in the 20 sessions, and made 6 tests pass. The other 16 ran 17 to 147 minutes
(median 45) and made 25 pass. `apply` as one card (S7-1) ran 4 h 43 min: the model designed a
984-line file in its reasoning, wrote it in one call and never built it, and seven checkpoints in
a row began the same step again (D-047). Split into seven cards, six took 31 to 84 minutes; the
one still sized by its contents (S7d) ran 3 h 44 min and was stopped (D-053). Since then a card
carries at most two defects from earlier slices, and a session stops at about two hours without
its test passing.

## 6. Smaller findings

- **The locked tests aren't the spec.** S7's checks alone found 18 defects that no locked test
  reaches (D-058), and every later check found more; each went to a later card with a unit test,
  or was fixed by the reviewing model. The agent's recurring failure is trusting its own reading
  over a run: a Go API it misremembered, a comparison it took for a fault in correct code, Go's
  variadic rule taken for a toolchain bug.
- **A locked test was wrong.** One `adopt` script expected a line number from before the file was
  rewritten. The agent passed it by making `adopt` read a saved scan from an earlier run, which
  broke reruns, and noted "spec silent, test decides" without raising it as `AGENTS.md` asks. The
  script, the code and the spec were fixed as logged interventions (D-062).
- **An instruction nobody gave.** In S10-1 the agent quoted "then stop and wait for me" from a
  harness reminder that never said it, and ended 17 minutes in with the card's tests never run.
  The words appear first in its own reasoning (D-063). `AGENTS.md` now lists the only three things
  that end a session.
- **A card that names the traps works.** S10-2's card named the functions to reuse and the
  mistakes earlier slices made (a stale scan, `null` lists, a boolean-only default); both tests
  passed on their first run, 17 minutes in (D-064). Tier 2's cards are written the same way.

## 7. The goals after Sprint 1

| Goal | Status |
|---|---|
| G1 Tier 1 works | met: 31/31 |
| G2 At least 20 of 25 tier 2 tests | 0/25, Sprint 2 |
| G3 It works on Glas | Sprint 2 (S19) |
| G4 Live switch in the demo | Sprint 2 (S17, S19) |
| G5 At least 80% of `src/` commits by the local model | 89% so far |
| G6 The result is measured | on track: every session has its Measurements; this document draws on them |
| G7 Two recorded UX runs | not started: run 1 of U1 to U9 (tier 1) goes into Sprint 2's first week |

## 8. Sprint 2

Tier 2, 25 tests, planned on 13 Dec as ten cards (`docs/PLAN.md`, D-066), in the plan's priority
order: the OFREP provider (S16), flagd and `toggle` (S17), the deploy snippets (S18) and Glas end
to end (S19) first, since Demo Day needs them; then pull requests (S15) and GitHub sign-in (S14);
then the model-backed `propose` (S13); then jobs (S11a, S11b) and chi/gin routers (S12). Each card
names the functions to reuse, the traps tier 1 fell into and the unit test to write first, and
carries at most two defects from earlier slices. Planning found twelve spec gaps (answered, Q23 to
Q34) and two locked scripts that could never pass (fixed as logged interventions, D-065).

By the sprint review on 21 Dec: S16 to S19, 40 of 56 if on time, with the Glas demo (UX test U15)
run live. If time runs short, S12 is cut first, then S11b, S11a and S13; goal G2 (20 of 25) holds
as long as S11a is done.
