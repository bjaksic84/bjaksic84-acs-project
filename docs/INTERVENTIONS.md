# Interventions

Every time someone other than the coding agent changes what the agent does or what it produced,
it is logged here: the owner, the reviewing model (Claude Opus 5.5), or anyone else. There is no
hands-off rule; the point is that every intervention is visible and counted. The coding agent
doesn't edit this file.

## What counts

- Typing anything into a session after the standard prompt (a hint, a correction, "stop", "try
  X"). Answering a permission prompt doesn't count, unless the answer redirects the work.
- Changing, reverting or fixing anything in `src/`, or its commits.
- Changing a locked file (tests, spec, plan, `AGENTS.md`, `opencode.json`, CI). These also need a
  `Locked-change:` trailer.
- Restarting a session early, changing a setting (context length, model, sampling) mid-slice, or
  repairing the environment (LM Studio crashed, Tailscale down).
- Deciding to move on with tests still failing.

## Kinds

| Kind | Meaning |
|---|---|
| `hint` | Pointed the agent at something: a spec section, a file, a function, an error it missed |
| `correct` | Told it its approach is wrong, or what to do instead |
| `unstick` | Broke a loop: stopped it, restarted the session, narrowed the task |
| `fix` | Wrote or changed code in `src/` by hand (or had the reviewing model do it) |
| `revert` | Undid the agent's commits |
| `locked` | Changed a locked file: a wrong test, a spec gap, a plan change |
| `env` | Fixed the environment: the model server, the network, the machine, the harness config |
| `scope` | Changed what the agent works on: skipped a test, moved to the next slice |

## Log

One row per intervention. `Who` is `owner` or `opus-5.5`. `Minutes` is the person's time, rounded.
`Failure` uses the taxonomy in `docs/EXPERIMENT.md`. `Ref` is a commit or a session file.

| ID | Date | Session | Slice | Who | Kind | Failure | What happened, and what was done | Minutes | Ref |
|---|---|---|---|---|---|---|---|---|---|
| INT-001 | 2026-12-01 | 2026-12-01-S2-1 | S2 | owner (text by opus-5.5) | unstick | loop | After 94 minutes, 6 compactions and no code (it re-read the spec, the tests and the fixtures after every compaction, and two drafts of the code were cut off at the output cap), the owner stopped the agent at 13:27. At 13:45 he sent a process-only nudge drafted by the reviewing model: write each file with the write tool, no code in reasoning, files under about 150 lines, no re-reading unless a failure points to a line, `git status` after a compaction, basic first, commit when it passes. The first code came at 14:07 and all three `scan-env` tests passed by 15:40. Its blanket ban on re-reading also left the agent guessing a JSON shape its summaries had dropped, and set off a repetition loop at 14:14 (D-023). The owner let the session run to 15:47, 1 h 54 min past the 2-hour limit (D-025). | 25 | `docs/sessions/2026-12-01-S2-1.md` |
| INT-002 | 2026-12-01 | after 2026-12-01-S2-1 | S3 | opus-5.5 | locked | context | `AGENTS.md`: notes in the session file as the agent's memory across compactions, read with `git status` and `git log` after one; one narrow lookup for a missing detail; code written straight into files, never in reasoning or a reply; spec sections by line range; a plan only for the current test; commit when a test passes; `make score` once; a `_test.go` for every new file of code. `docs/sessions/TEMPLATE.md` gets a "Notes" section. Reason: S2's loop and lost details (D-023). | 0 | the commit with `Locked-change:` |
| INT-003 | 2026-12-01 | before S3 | S3 | owner | env | env | The output cap goes from 8,192 to 16,384 tokens (`limit.output` for the model in the owner's global OpenCode config). Reason: 10 responses cut off in S0 to S2, 7 of them in S2 (35 minutes), one in the middle of a file write; the compaction threshold doesn't move (D-024). | 5 | `docs/STACK.md` |
| INT-004 | 2026-12-02 | S3 attempt (discarded) | S3 | owner | unstick | loop | After 7 compactions and no code, the owner interrupted a turn OpenCode had timed at 2 h 4 min and typed: "stop, you have compacted several times in this session and each time you did the exact same checks, do one last pass of checks and note your findings so they get saved for the next compact round so they dont get repeated, or start writing now and fix the issues in the end". The agent took the first option: a 7 min 31 s thought, one grep and three more reads, then the eighth compaction. It wrote no code. Offering a check was the flaw (D-029). | not recorded | the attempt's export in `docs/sessions/exports/` |
| INT-005 | 2026-12-02 | S3 attempt (discarded) | S3 | owner | unstick | loop | 10 min 26 s later the owner interrupted again: "since you just compacted you lost context of the previous intervention: stop, you have compacted several times during this session and the checks you plan to do have been done several times and since you did not follow instructions in AGENTS.md to document the findings, details, decisions for this session, they got lost because of compaction, do whats left from those checks one last time in this pass and document them so you can begin writing, proceed". The agent planned five more reads and repeated the same 35-line plan at least six times in one thought. | not recorded | the attempt's export |
| INT-006 | 2026-12-02 | S3 attempt (discarded) | S3 | owner | unstick | loop | The owner stopped the attempt at about 3 hours, with no code and no commits, and discarded it: S3 starts again from `68b1a02` after INT-007 and INT-008 (D-030). | not recorded | the attempt's export |
| INT-007 | 2026-12-02 | after the S3 attempt | S3 | opus-5.5 | locked | context | `AGENTS.md` puts code first: three rules at the top (code first, settle questions by running, Notes are what survives), the basic test before the others, a "Settled" line in the Notes, and after a compaction the session file and git, then an edit or a test run (D-028). The session template gains "Settled". | 0 | the commit with `Locked-change:` |
| INT-008 | 2026-12-02 | before S3-1 | S3 | owner | env | loop | The model's reasoning effort goes from `xhigh`, the chat template's default, to `low` (D-026), set in LM Studio and checked with the reasoning test in `docs/STACK.md`; the sampling values LM Studio uses for the model are recorded there. | 10 | `docs/STACK.md` |
