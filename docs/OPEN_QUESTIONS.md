# Open questions

Unknowns to settle. Each says who can answer it and what it blocks. When one is answered, move it
to "Answered" with the date and where the answer is recorded.

## Open

**Q40. What does Ctrl-C do while `apply`, `adopt` or `provider add` runs?** (2026-12-31, the reviewing model,
from S11b's check; for the owner; it blocks nothing) Today the process ends where it is: interrupted during
`go test ./...`, `apply` leaves the gated files, `go.mod` and the flags package in the working tree, with no
commit and no message, and the next `apply` refuses the dirty tree. `flagwire apply admin | head -4` does the
same when `head` closes the pipe. The spec doesn't say. Lean: roll back as in 6.6, print
`flagwire: interrupted` and exit 1; about 15 lines and one test, as a small defect on S12's card.

## Answered

**Q39. What does `propose` do when a model is configured only in part?** It exits 1 before it scans and
names what is missing, the base URL or the model name (2026-12-26, the owner's choice, the reviewing
model's lean). 7.3 says so now, and S13's card. D-073, INT-089. The question: 5.1 calls a model
configured when `[llm]` is there or `FLAGWIRE_LLM_BASE_URL` is set, so either half can be absent; the
request would go to an empty address, or ask for a model without a name.

**Q4. The GitHub OAuth app for the device flow.** The owner created it on 2026-12-23: its public client
id is in D-065 and is 7.4's default (`defaultClientID` in `internal/cli/auth.go`, S14). INT-086. How it
was made, should it be needed again: GitHub, Settings, Developer settings, OAuth apps, New OAuth App;
homepage and callback both `https://github.com/bjaksic84/bjaksic84-acs-project` (the device flow never
uses the callback); "Enable Device Flow" on; "Expire user access tokens" off, since flagwire stores one
token and can't renew it; no client secret.

**Q38. What does `pr` do when GitHub can't be asked for the default branch?** It exits 1 before it
pushes, with GitHub's reason and `; pass --base BRANCH`; `main` stands in only when the answer names no
default branch (2026-12-23, the owner's choice, the reviewing model's lean). 7.5 says so now, and S14
carries the fix. D-072, INT-082, INT-084. The question: 7.5 said "else `main`", so S15's `pr` opened a
pull request against `main` after a 500, and pushed the branch before it said that a token was rejected.

**Q37. What does `pr` do on a `flagwire/` branch without flags to list?** With no flagwire commit it
exits 1 before it pushes, `flagwire: no flagwire flags on <branch>`; a key in a `Flags:` trailer that
`flags.json` no longer has stays out of the body, and when none is left the same
refusal applies (2026-12-22, the owner's choices, the reviewing model's leans). 7.5 says so now, and
S15's card. D-071, INT-078, INT-079. The question: 7.5 took the title, the version and the table from
the newest flagwire commit and the defaults from the manifest, and said nothing for either missing.

**Q36. What is `--file` relative to, and may it be absolute?** Relative to the module (`--dir`), as
`flagd_file` is; an absolute path is used as it is, by `sync flagd`, `toggle`, `status` and
`deploy snippet`, and Compose prints it without `./` (2026-12-22, the owner's choice, the reviewing
model's lean). 7.7 and 7.8 say so now; S19 carries the fix. D-070, INT-076, INT-077. The question:
the code joined every path to the module, so `sync flagd --file /tmp/x.json` wrote
`<module>/tmp/x.json` and printed `wrote /tmp/x.json`.

**Q35. A non-boolean manifest flag that is already in the flagd file: kept or removed?** Kept: its
entry stays as it is, with the warning on stderr and no line of its own (2026-12-22, the owner's
choice, the reviewing model's lean). 7.7 says so now; the code already does it. D-070, INT-077. The
question: 7.7 skipped a non-boolean flag and removed flags not in the manifest, and such an entry,
which only a hand-edited file has, was neither (the S17 review, D-069).

**Q1. Docker Compose or Kubernetes for the flagd demo on Glas?** flagd in Docker beside Glas's
`make run`, as UX test U13 does: `docker run` of the pinned image with `flags.flagd.json` mounted,
Glas on the host with `FLAGWIRE_PROVIDER=ofrep`; the Compose snippet is shown, and U14
(Kubernetes) is optional, not part of the demo (2026-12-13, the owner's choice, the reviewing
model's lean: a change reaches flagd in seconds, a ConfigMap's in up to a minute). D-065.

**Q5. The digest of `ghcr.io/open-feature/flagd:v0.18.2`.**
`sha256:a1b6de22ef4f8a4f10af2f9d0009ccef946d707d4211db342f0f2422778b764a`, from
`docker buildx imagetools inspect` on the owner's Mac (2026-12-13). Spec section 10 and UX test
U15 name it; Glas's demo passes it with `--image`. D-065.

**Q23 to Q34: tier 2's gaps, found while planning tier 2 (2026-12-13).** Each answer is the
reviewing model's lean, accepted by the owner; the spec says so now. D-065, INT-070.

- **Q23. What trailers does `provider add`'s commit carry, and which commits does `pr` read?**
  `Verified:` and `Generated-by:`, no `Flags:`; `pr`'s flagwire commits need both `Generated-by:`
  and `Flags:`, so a pull request after `provider add` is still titled after the newest gating or
  adopting commit (7.5, 7.6).
- **Q24. Where does `sync flagd` say it skipped a flag that isn't boolean?** On stderr,
  `flagwire: warning: <key> is not a boolean flag; skipped` (7.7). `flagd/basic-sync` forbids it on
  stdout.
- **Q25. What happens to a flag that is already in the flagd file?** Its whole entry is kept as it
  is (its `defaultVariant`, any targeting), and so is every top-level key besides `flags`; only
  missing manifest flags are added, in the standard shape, and flags not in the manifest removed
  (7.7). The literal reading kept only `defaultVariant`.
- **Q26. How does `status` show the flagd field?** The plain line ends `  flagd <value>`; the value
  is the flag's `defaultVariant` as written, or `missing`; a flagd file that isn't valid JSON is
  exit 1 (6.8).
- **Q27. What does `pr` do when neither `<remote>/<base>` nor `<base>` exists, and what does it
  print for a dirty tree or no repository?** Every commit reachable from `HEAD` (the standard
  script's `--base develop` needs it); `flagwire: working tree has uncommitted changes; commit or
  stash them`; `flagwire: no remote "<remote>"; pass --repo OWNER/NAME`, or that the remote's URL
  isn't a GitHub repository (7.5).
- **Q28. What does `apply` do with a gin candidate, and which gate does chi's `Handle` get?**
  Refuses it before any change, exit 1, `flagwire: <id> is a gin route; gating gin routes isn't
  supported yet`; chi's `Handle` takes an `http.Handler`, so `Gate` (7.2).
- **Q29. Where does `deploy snippet --file` show the path?** In the Compose snippet's first comment
  line and volume source; the path inside the container and the ConfigMap's key stay
  `flags.flagd.json` (7.8).
- **Q30. What does `toggle` print when the file is missing, and do `sync`, `toggle` and `deploy`
  need `init`?** `flagwire: <path> does not exist; run flagwire sync flagd`, as `deploy` says; all
  three need `init` (exit 4), since they read `flagd_file` (7.7).
- **Q31. `auth logout` when not logged in; the device flow without a client id; an expired code?**
  `logged out of github`, exit 0; exit 1 with `flagwire: no GitHub OAuth client id; set
  FLAGWIRE_GITHUB_CLIENT_ID, or use --token-stdin or --with-gh`; exit 1 once `expires_in` passes
  (7.4).
- **Q32. How long does `propose` wait for the model, and what does a retry send?** At most 5
  minutes a request, a timeout counting as unreachable; a retry sends the model's own reply as an
  assistant message, then the problems (7.3).
- **Q33. What does `provider add ofrep` print?** `added provider ofrep`, then `apply`'s
  `generated`, `verified` and `committed` lines (7.6).
- **Q34. What is the `target` of a `go` statement whose callee isn't a named function?** The called
  expression as `go/types.ExprString` prints it, with `anonymous` false (7.1).

**Q22. What does `status` print for a flag that isn't boolean?** Its default as JSON on the plain
line (`default "blue"`, `default 3`), `on` or `off` for a boolean; in `--json`, `default` is the
manifest's `defaultValue` as it is (2026-12-12, the owner's choice, the reviewing model's lean).
6.8 says so now. D-063, INT-066. The question: 6.8's plain line is `<key>  default <on|off>  <N>
uses`, but `flags.json` keeps flags of any type (5.2), and reading `defaultValue` as a bool, as
`manifest.FlagOf` does, fails on a string flag. No locked script has one.

**Q21. What does `adopt` print when every read of a name is adopted already?** As `apply` does:
`nothing to adopt: <NAME>, ... already adopted`, exit 0, no branch and no commit; adopt exits 1
only when every name has a skipped read (2026-12-11, the owner's choice, the reviewing model's
lean, which S9b's agent had built). 6.7 says so now. D-062, INT-061. The question's history:

> **Q21. What does `adopt` print when every read of a name is adopted already?** (owner) 6.7 now
> leaves an adopted read alone (INT-054), so `adopt` run again on a name changes no file. 6.7 doesn't
> say what it prints or whether that is "adopted nothing" (exit 1) or, as `apply` does,
> `nothing to apply: <keys> already gated` (exit 0, no branch, no commit). No locked script reruns
> `adopt`. The reviewing model's lean: as `apply`, `nothing to adopt: <names> already adopted`, exit
> 0, and a name whose reads are partly adopted adopts the rest. Found 2026-12-10 (D-061). Blocks
> nothing before S9b's scripts pass.

**Q20. What does a `flagwire.toml` that doesn't parse do?** Every command that reads it fails
before any change, exit 1, `flagwire: flagwire.toml: <the parser's message>`; `init --force`
rewrites it without reading it (2026-12-10, the owner's choice, the reviewing model's lean). 5.1
says so now. S16 carries the code, the first card after S10 that works in `internal/config`.
D-060, INT-050, INT-051. The question's history:

> **Q20. What does a `flagwire.toml` that doesn't parse do?** (owner and the reviewing model) S8
> read it with a TOML parser in `internal/config`. A typo anywhere in the file now stops `apply`
> (exit 1, `parse flagwire.toml: ...`), while `scan` drops the error and stops seeing flagwire's
> flags package, and `propose` drops it and ignores `[llm]`, both without a word; before S8 their
> line scans read past it. 5.1 doesn't say. The reviewing model's lean: exit 1 in every command
> that reads it (section 4: a file). Found 2026-12-10 (D-059).

**Q19. What does `apply` do when its commit fails after verification passed?** It rolls back as
in 6.6, unstages its files, switches back to the branch it started on, deletes the branch it
created, prints git's error and exits 1; `--no-commit` leaves the commit to the user (2026-12-10,
the owner's choice, the reviewing model's lean). 6.5 says so now, and 6.7 for `adopt`. S9b carries
the code. D-060, INT-050, INT-051. The question's history:

> **Q19. What does `apply` do when its commit fails after verification passed?** (owner and the
> reviewing model) A pre-commit hook that fails, or a missing git identity, makes step 8's
> `git commit` fail. S8's `apply` then exits 1 with git's message and leaves every change staged
> on the new `flagwire/<keys>` branch it switched to; a rerun is refused as a dirty tree. 6.6 says
> what a failed verification does and 6.5 what a failed step 6 does, not this. The reviewing
> model's lean: roll back as for step 6, so `apply` either commits or changes nothing. Found
> 2026-12-10 (D-059).

**Q18. What does an explicit `commands = []` under `[verify]` mean?** It verifies nothing, and
`apply` and `adopt` print `flagwire: warning: verification skipped`, as `--no-verify` does; without
`[verify]` or its `commands`, the template's three run (2026-12-09, the owner's choice, the
reviewing model's lean). 5.1 says so now, with the refusal of an empty entry (D-055). S8's card
carries it. D-056, INT-044. The question's history:

> **Q18. What does an explicit `commands = []` under `[verify]` mean?** (owner and the reviewing
> model) 5.1 gives the template's three commands and says how each runs; it doesn't say what an
> empty list does, or a missing `[verify]`. S7e runs the template's three in both cases, so a user
> who empties the list to turn verification off gets all three, and `verified:` lists commands they
> removed. The reviewing model's lean: a missing key keeps the template's three (as now); an
> explicit empty list verifies nothing and prints `flagwire: warning: verification skipped`, as
> `--no-verify` does. Blocks: S8. Found 2026-12-09 (D-055).

**Q17. What does `apply` print in the cases 6.5 leaves open?** (2026-12-09, the owner's choices,
each the reviewing model's lean) The S7a agent's messages for the argument forms and for running
outside git are in 6.5 as they were written. `--key ""` is a key like any other, so section 8
refuses it. Under `--json`, `note:` lines go to stderr (section 4). The toggles error and note name
`adopt --key <key> <NAME>` for one toggle and the names alone for several, since 6.7's `--key` takes
one name. S7g's card carries the `--json` rule, S9's the toggles messages and `--key ""`. D-056,
INT-044. The question's history:

> **Q17. What does `apply` print in the cases 6.5 leaves open?** (owner and the reviewing model) The
> S7a agent filled them in without writing a question (`AGENTS.md` asks for one when a test needs
> what the spec doesn't say, and no test reaches these): both argument forms at once, `--candidate`
> without `--key`, `--key` without `--candidate` and no arguments exit 2 with messages of its own
> (section 4: wrong arguments); outside a git repository without `--no-commit`, exit 1 with
> `flagwire: outside a git repository; pass --no-commit` (a refused precondition). The codes follow
> section 4; the messages are the agent's. `--key ""` counts as no `--key`, though section 8 names
> `""` as a key it refuses. Two more gaps: with several toggles the note suggests `flagwire adopt
> --key <key> A B`, which 6.7 refuses (`--key` takes one name only); and the note goes to stdout,
> where `--json` allows nothing but the document (section 4). The reviewing model's lean: write the
> agent's messages into 6.5 as they are, print `note:` lines on stderr under `--json`, and settle the
> several-toggles note with 6.7 before S9. Blocks: S7g (`--json`), S9 (the several-toggles note).
> Found 2026-12-08 (D-050).

**Q13. Should route-table entries be limited to struct types declared in the module?** Yes
(2026-12-09, the owner's choice, the reviewing model's lean): only the module's own struct types
count, a named type declared in it or a `struct{...}` written out in its code, so
`&http.Server{Addr: "/run/app.sock", Handler: mux}` is no longer a route. 6.3.2 says so now; no
locked test changes. S10's card carries the code. D-056, INT-044. The question's history:

> **Q13. Should route-table entries be limited to struct types declared in the module?** (owner and
> the reviewing model) Spec 6.3.2 counts any struct literal with one pattern-shaped constant string
> and a handler-typed field, so `&http.Server{Addr: "/run/app.sock", Handler: mux}` is a route
> `/run/app.sock` (the S3 review's probe), and `apply` would gate the whole server. Every table in the
> suite and in Glas is a type of the app's own. Limiting it to the module's own struct types would fix
> this without changing a test. Blocks nothing in tier 1; worth deciding before S7 (apply) runs on
> real apps. Found 2026-12-05.

**Q16. What does the heuristic do with a key that slugs to nothing?** It leaves the feature out
(2026-12-07, after S6, the owner's choice): 6.4 rule 4 says so now. The S6 review widened it to
every key that can't name a Go constant (`2fa`, `beta.v2`) and to two keys that name the same one
(`beta-2`, `beta2`): `apply`, `adopt` and `provider add` refuse them with exit 2 (section 8). The S7
card carries the code. D-044, INT-027. The question's history:

> **Q16. What does the heuristic do with a key that slugs to nothing?** (owner and the reviewing
> model) 6.4's slug rules can leave no characters: a first segment `_` (`/_/x`) or a toggle `FF_`
> gives the key `""`, and the S5 code proposes a feature with that key, which `apply` can't name and
> the flags package can't turn into a constant. No fixture or Glas route has one. A line in 6.4,
> "features whose key is empty are left out", would settle it without changing a test. Blocks nothing
> in tier 1; worth deciding before S7 (apply). Found 2026-12-06.

**Q14. May the agent read again the spec lines its own Notes cite, when the Notes lost a fact?**
Yes, once after each checkpoint, and the rule goes into the Notes in the next call (2026-12-06,
after S5, which guessed the plain-`propose` rule the same way). D-041, INT-025. The question's
history:

> **Q14. May the agent read again the spec lines its own Notes cite, when the Notes lost a fact?**
> (owner and the reviewing model) In S4 the Notes written at 11:28 had the three SDK import paths; the
> rewrite at 11:35 kept "Exact method tables (SPEC.md:287-301)" but dropped the paths, which are in
> those lines. After the next checkpoint the spec was closed (unless a failing test names a line), so
> the agent guessed the paths wrong and matched by substring, which no test catches. S2 had the same
> shape (a JSON shape its summaries dropped, INT-001); S3's second start shows the other side, a
> re-reading exception that turned into loops (D-031; D-032 removed it). A narrow form: a line range
> the Notes already cite may be read once more, and the missing fact goes into the Notes in the same
> step. Decide after S5, whose slug rules (6.4) are the same kind of fact. Found 2026-12-06.

**Q15. Should S4's two defects be fixed before `apply` runs on real code?** Yes, by the agent
(2026-12-06, the owner): spec 6.3.3 says both rules outright, and the S7 and S10 cards carry the
two fixes, each with a unit test as "the test". D-039, INT-022. The question's history:

> **Q15. Should S4's two defects be fixed before `apply` runs on real code?** (owner) `flagwire scan`
> panics when a file that imports the flags package calls `Enabled`, `Gate` or `GateFunc` on anything
> but a plain name (`slog.Default().Enabled(ctx, slog.LevelDebug)`), and it counts vendor SDK calls
> under any import path containing `openfeature`, `launchdarkly` or `unleash` (LaunchDarkly v5,
> `unleash-client-go`, an app's own `openfeature` package). No locked test reaches either. Options: a
> logged `fix` by the reviewing model, a new locked script that makes the agent fix them, or leaving
> them as findings for the report. The crash matters once `apply` (S7) adds the flags import next to
> other code, and for the Glas demo. Found 2026-12-06.

**Q12. Should OpenCode stop sending the agent's earlier reasoning back?** Not by dropping it at
every step (2026-12-05, the reviewing model, from S3). The harness did that from the third S3 start,
and each request then changed an earlier message, so LM Studio processed most of the conversation
again for every step: 77 of 147 minutes of first-token waits, median 34.5 s against 2.5 to 3.6 s
before. Compactions came every 29 minutes instead of 17, but the reasoning budget and effort `low`
share that gain. Off from S4; batches are the fallback. D-037, INT-020. The question's history:

> **Q12. Should OpenCode stop sending the agent's earlier reasoning back?** (owner and the reviewing
> model) In S2, 77% of what the agent generated in its own steps was reasoning, and OpenCode sends it
> back with every request (`docs/STACK.md`), so it stays in the prompt until the next compaction:
> about 40% of what fills the window between compactions. Without it, compactions would come less
> often. OpenCode decides per model with an `interleaved` setting on the provider (its default for
> reasoning models has changed between versions), so a model entry with `"interleaved": false` should
> stop it. Risk: the model loses its earlier thoughts between tool calls and may plan each step again;
> Qwen's own chat templates drop reasoning from earlier turns. Test outside a slice: a short session
> with that setting, checking in the LM Studio log that the next request no longer carries earlier
> reasoning, then compare reasoning per step. Not changed for S3, which measures D-023 and D-024
> first. A related note: S2's one repetition loop (a paragraph about 60 times) came from conflicting
> instructions, not sampling; if loops recur without that, the sampling settings are the next suspect.
> Update 2026-12-02, from the discarded S3 attempt and OpenCode 2.4.1's source: there is no
> `interleaved` setting for this provider, and its OpenAI chat route sends every earlier step's
> reasoning as `reasoning_content`. Qwen3.8's template has `preserve_thinking` (default true), but set
> to false it still keeps every step after the last user message, which in an agent session is all of
> them. So the only switch would be a plugin that drops reasoning from older steps before each request
> (D-027 keeps one in reserve). At reasoning effort `low` (D-026) there may be little left to drop;
> the restarted S3 shows how much. The attempt's loops came at xhigh, without conflicting
> instructions, so effort comes before sampling as the suspect.
> Update 2026-12-04, from the second S3 start: at effort `low` the thoughts were still 7,000 to 15,000
> tokens each, so there was plenty to drop. From the third start the harness drops reasoning from all
> but the last two steps (D-032), and LM Studio caps each step's thinking at 4,096 tokens. The review
> checks the plugin log ("reasoning dropped from N earlier steps") and whether the agent re-plans more
> often without its earlier thoughts.

**Q10. Should the 8,192-token output cap change?** Yes, to 16,384 (2026-12-01, the reviewing model,
from S0 to S2). Ten responses were cut, seven in S2, about 35 minutes of generation, one in the
middle of a file write; OpenCode's buffer of at least 16K already covers a 16K allowance, so
compaction comes no earlier. D-024, INT-003.

**Q11. Why does shared GPU memory rise during a session?** It rises once, at the first compaction
(the owner, S2), from 0.4 to 1.2 GB, and stays there (2026-12-01). It doesn't slow the model:
generation speed falls in a straight line with context in every session (S2: r = −0.98 over 90
responses, 29.4 tok/s at 15K, 26.4 at 48K), with no break at the first compaction. The first summary
request is the first time LM Studio sees a second, different prompt, which fits a buffer it keeps
from then on. No action.

**Q9. Why do some steps wait minutes for their first token?** Each one is a compaction summary
written in the background, ahead of the session's next step (2026-12-01, the reviewing model, from
the S0 and S1 exports and OpenCode's compaction docs). OpenCode starts the summary halfway between
the first response after the last compaction and the threshold (49,152 tokens) and swaps it in at
the threshold. LM Studio serves one prediction at a time, so the agent's next request waits until
the summary is written. Every wait matches a summary's tokens at the session's median speed. S1: 94
s for 2,401 tokens (applied at 10:44), 135 s for 3,531 (applied at 11:02), and 116 s for about 3.0K
never applied, as the session ended first; the summaries started at 34.7K, 35.0K and 37.2K, at the
first steps past the halfway points (about 31K, 34K and 36K). S0: 96, 263, 176 and 151 s for its
four applied summaries; 311 s for one of about 8K tokens at 17:31, likely cut at the output cap and
written again at 17:37 (Q10); 128 s for one never applied at 17:54. Those two are the 72.5K input
and 11.9K generated tokens that S0's transcript doesn't account for. S0's step at 17:09:26 was not a
wait: its tokens came before OpenCode recorded the first one. The S1 review fixed
`session_stats.py`, which had missed the S1 wait at 10:49:43, and it now lists the summaries beside
the waits. The waits took 5.8 of S1's 35 minutes and 18.7 of S0's 79; summaries never applied took
1.9 and 7.3. Prompt processing isn't the cause: LM Studio keeps the shared start of the prompt, and
the other steps waited a median 2 to 3 s. D-021 keeps background compaction on. Confirmed by the
owner's LM Studio log for S1: at 10:39:38, 10:49:33 and 11:09:47 two requests arrive together, the
agent's step and the summary, which has one message fewer. LM Studio runs the step, then the summary
(its prompt processed in 2 s, from the shared start; then 87, 129 and 110 s of generation at 27.4 to
27.7 tok/s), and the agent's next step waits behind it. The log also explains the first step's 49 s:
OpenCode's session-title call ran first (10:37:46 to 10:38:09), then the agent's 12.9K-token prompt
took 25 s, as `docs/STACK.md` measured. The title call and the summary never applied make up S1's
3,514 tokens outside the transcript.

**Q3. Can the coding set-up use a 64K context?** Yes (2026-11-26, owner measured). At 65536 the
model uses 14.9 of 16 GB of GPU memory. Short prompts run at about 30 tok/s at either length; a
13K-token prompt runs at about 30 tok/s at 32K and 20 tok/s at 64K. Chosen: 65536 (D-013,
`docs/STACK.md`). The slowdown was the cache spilling into shared memory; with a Q8_0 KV cache
and other GPU apps closed, everything fits and the long prompt runs at about 30 tok/s too (D-016).

**Q2. Where does the Glas pull request go?** A draft pull request to Glas (2026-11-26, owner;
EloRSL agreed). D-017.

**Q6. The model's licence.** Apache-2.0 (2026-11-26, owner and the reviewing model). The
quantised weights inherit the base model's licence, and Qwen3.8-27B is Apache-2.0.
`docs/LICENSES.md`.

**Q7. Does `opencode.json` match the installed OpenCode?** Yes, after two changes (2026-11-26,
owner). OpenCode V2 refused the edit to `tests/README.md` and read `AGENTS.md` with a tool call.
The model is reached through a custom OpenAI-compatible provider (D-014) kept in the owner's
global config, because `{env:...}` in `settings.baseURL` wasn't applied (D-015).

**Q8. What do `opencode stats` and `opencode session export` record?** (2026-11-30, the reviewing
model, from the S0 export) `opencode stats --project . --models` gives per-model totals for the
project over the year (tokens, steps, cost), not one session's. The sanitised export gives, for
every step: start, first-token and end times; input, output and reasoning tokens; the finish
reason; each tool call's name, status, error type and timings; and each compaction's reason and
tokens. It redacts the prompt, the reasoning, the text, tool inputs and outputs, compaction
summaries and paths, so it can't show which commands ran. Cache tokens are always 0 with LM
Studio. So every "Measurements" field except the score and the GPU readings comes from the export
(D-019). `opencode stats` counts the agent's steps only, not compaction summaries
(2026-12-01: S0 and S1's steps add up to its 4.9M).
