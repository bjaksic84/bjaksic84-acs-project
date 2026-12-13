# Sprint 1 milestone (self-submitted on Moodle by Sun 13 Dec)

**flagwire**, Agentic Computer Science, UL FRI 2026/27. Bojan Jakšić.
Repository: https://github.com/bjaksic84/bjaksic84-acs-project

flagwire is a Go command-line tool that puts an existing app's routes and `FEATURE_X` switches
behind OpenFeature flags. Its code is written by a local model, Qwen3.8 27B quantised to about 3
bits (IQ3_S), in LM Studio on one 16 GB gaming GPU, through OpenCode. Claude Opus 5.5 wrote the
spec and 56 locked acceptance tests before any code, and reviews every session.

## The score

Sprint 1's goal was tier 1 (`init`, `scan`, `propose`, `apply` with verification and rollback,
`adopt`, `status`). It is done: **31 of 31 tier 1 tests pass, 31 of 56 in all** (tier 2: 0 of
25, planned for Sprint 2). Every number below comes from `docs/metrics/score.csv`,
`docs/INTERVENTIONS.md` and the session files in `docs/sessions/`.

| Feature (tier 1) | Basic | Standard | Advanced | Passing | Slice |
|---|---|---|---|---|---|
| `cli` | 1 | 1 | 1 | 3/3 | S0 |
| `init` | 1 | 1 | 1 | 3/3 | S1 |
| `scan-env` | 1 | 1 | 1 | 3/3 | S2 |
| `scan-routes` | 1 | 1 | 1 | 3/3 | S3 |
| `scan-flags` | 1 | 1 | 1 | 3/3 | S4 |
| `propose` | 1 | 1 | 1 | 3/3 | S5 |
| `apply` | 1 | 2 | 2 | 5/5 | S7a to S7g |
| `apply-verify` | 1 | 1 | 1 | 3/3 | S7f, S8 |
| `adopt` | 1 | 1 | 1 | 3/3 | S9b |
| `status` | 1 | 1 | | 2/2 | S10 |
| **Tier 1** | **10/10** | **11/11** | **10/10** | **31/31** | |

The score after each session (locked tests passing, of 56):

| Session | S0 | S1 | S2 | S3 | S4 | S5 | S6 | S7-1 | S7a | S7b | S7c | S7d | S7e | S7f | S7g | S8 | S9a | S9b | S10-1 | S10-2 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| Date | 30 Nov | 1 Dec | 1 Dec | 5 Dec | 6 Dec | 6 Dec | 7 Dec | 7 Dec | 8 Dec | 8 Dec | 8 Dec | 8 Dec | 9 Dec | 9 Dec | 9 Dec | 10 Dec | 10 Dec | 11 Dec | 12 Dec | 12 Dec |
| Minutes | 79 | 35 | 234 | 147 | 59 | 28 | 34 | 283 | 37 | 84 | 48 | 224 | 31 | 43 | 84 | 49 | 103 | 185 | 17 | 26 |
| Score | 3 | 6 | 9 | 12 | 15 | 18 | 18 | 18 | 19 | 19 | 19 | 19 | 20 | 23 | 24 | 26 | 26 | 29 | 29 | 31 |

S6, S7b, S7c and S9a had no acceptance test of their own (unit tests against golden files); S7d
and S7-1 were stopped (below).

**What it cost:** 20 sessions, 30.5 hours of agent time, 2.27 million generated tokens (67% of
them reasoning) at a median 27.6 tokens a second, 3,759 tool calls, no money. Two more S3 starts
(about 3 hours each, no code) were discarded before the set-up below was right.

## The interventions so far

67, every one logged with who, what kind and which failure it answered:

| Who | Kind | Count |
|---|---|---|
| Reviewing model (Opus 5.5) | `locked`: changed the agent's instructions, the harness, a slice card, the spec, or (once) a wrong test | 40 |
| Reviewing model | `fix`: wrote code in `src/` at the owner's request | 6 |
| Owner | `unstick`: stopped a loop or nudged ("WRITE CODE") | 11 |
| Owner | `env`: model server settings, the output cap, sampling | 6 |
| Owner | `correct`, `scope` | 2, 2 |

By the failure they answered: `context` 22, `spec-miss` 14, `loop` 13, `logic` 7, `env` 7,
`tooling` 3, other 1. 22 happened during a session, 45 between sessions.

The local model wrote 56 of the 63 commits that change `src/` (89%); the reviewing model's six
fixes added 1,875 of the 13,342 lines added to `src/` (14%).

## The finding: fit every step to the window

A 27B model at 3 bits finishes slices on its own when every step fits in what its context holds,
about 34K tokens between two checkpoints. Three things made the work fit, each found by a
measured failure.

1. **Load and inference settings.** 64K of context with the KV cache quantised to Q8_0: with a
   16-bit cache, 2 to 3 GB spilled out of the GPU and long prompts ran at 20 tok/s instead of 30.
   Reasoning effort `low`, not the template's `xhigh`, which made the model re-check one sorting
   question more than six times in a 10-minute thought. Qwen's thinking-mode sampling instead of
   temperature 0.1, which looped word for word. A 4,096-token reasoning budget that ends a thought
   with one action. An output cap of 16K (ten responses were cut off at 8K). Earlier reasoning is
   kept: dropping it broke the prompt cache, and S3 spent 77 of its 147 minutes waiting for first
   tokens. Before these, two S3 starts wrote no code in six hours.
2. **A harness that remembers for the model.** An OpenCode plugin replaces the model's own
   summary at each checkpoint with the agent's Notes (at most 6,000 characters), flags a stretch
   that changed nothing or ran no test, and reminds it to build. `AGENTS.md` tells the agent how
   small its context is: one step of at most about 150 lines, a skeleton that compiles first, a
   build after every edit. The owner stepped into a session (a stop, a nudge, an answer) 12
   times in the first 8 sessions and the 3 discarded starts, and 4 times in the 12 sessions since
   these rules came in (S7a on).
3. **Slices sized by what one stretch holds, not by what the feature needs.** The four sessions
   sized by the feature (S2, S7-1, S7d, S9b) took 926 of the 1,830 minutes (51%), got 5 of the 6
   unstick or correct messages, and made 6 tests pass. The other 16 ran 17 to 147 minutes (median
   45), and made 25 pass. `apply` was one card that ran almost five hours without building its
   code; split into seven, six of them took 31 to 84 minutes each, and the one still sized by its
   contents (S7d) ran almost four hours and was stopped.

Next: tier 2 (25 tests: the OFREP provider, flagd, deploy snippets, the Glas demo, pull requests,
GitHub sign-in, the model-backed `propose`, jobs, chi and gin), cut into cards of the same size.
