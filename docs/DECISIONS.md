# Decisions

Why things are the way they are. Newest last. Anyone may add an entry (the coding agent too, for
choices inside `src/`); an entry is never edited afterwards, only superseded by a later one.

## D-001 Go is both the implementation language and the only target (2026-11-09)

flagwire is written in Go and edits Go code. Go's standard library parses and type-checks Go
(`go/ast`, `go/types`), so finding routes and rewriting them needs no extra tooling; the result
is one static binary; the demo app, Glas, is Go. TypeScript and Next.js targets, Vercel Flags and
platform environment variables are kept in the plan for after the course (Vercel Flags has no Go
SDK, so for a Go app it would only mean environment variables).

## D-002 OpenFeature, with flags defaulting to on (2026-11-09)

Generated code calls the OpenFeature Go SDK (v1.20.0), so any backend works and the flags file is
OpenFeature's `flags.json` manifest. Every gate falls back to "on", so applying flagwire never
changes behaviour until someone switches a flag off.

## D-003 Two providers: environment variables and flagd over OFREP (2026-11-09)

The env provider is generated (an in-memory provider filled from `FLAG_<KEY>` variables at
startup), because the contrib `from-env` provider expects JSON values in its variables. The
runtime provider is OFREP (`providers/ofrep` v0.1.7) pointed at flagd v0.18.2, so a flag can be
switched without a restart and without a vendor account.

## D-004 OpenCode is the harness; no harness comparison (2026-11-09)

Antigravity can't use a custom or local model in its IDE or app, so it is dropped. OpenCode talks
to any OpenAI-compatible server, loads `AGENTS.md`, and has per-path permissions, which is what
locks the tests from the agent's side. Only one harness is used, so the results are about the
model, not a harness comparison.

## D-005 The model runs in LM Studio on the Windows PC, reached over Tailscale (2026-11-09)

Kept separate from the owner's Homebase set-up on purpose. LM Studio listens on the PC only;
`tailscale serve` exposes it over HTTPS to the tailnet; an LM Studio API token is required. The
endpoint and token come from environment variables (`LM_BASE_URL`, `LM_API_TOKEN`), so the
tailnet's name and the token stay out of this public repository.

## D-006 Tests are grouped by feature and level, and tiered (2026-11-09)

Each feature has basic, standard and advanced scripts; each script has a tier. Feature grouping
keeps a test's meaning stable however the work is sliced; levels show where the model's ability
runs out; tiers order the work. Slices in `docs/PLAN.md` point at features.

## D-007 A test harness of our own instead of `testscript` (2026-11-09)

The runner in `tests/internal/script/` uses only the standard library and borrows testscript's
txtar format. It adds what flagwire needs: Go-aware comparison (`cmpgo`), JSON subset matching,
fake OpenAI-compatible and GitHub servers, Glas and network conditions, and a lint that catches a
broken script before any flagwire exists. No third-party code sits between the agent and its
definition of done.

## D-008 The definition of done is locked, and changes are interventions (2026-11-09)

`tests/`, the spec, the plan, `AGENTS.md`, `opencode.json` and CI are hashed (`tests/SHA256SUMS`),
guarded by a pre-commit hook and by OpenCode's permissions, and audited in CI (`Locked-change:`
trailers). There is no hands-off rule, but every intervention is logged
(`docs/INTERVENTIONS.md`), by the owner or by the reviewing model.

## D-009 Golden files are checked by building and running them (2026-11-09)

Every expected rewrite was built, vetted and tested inside its fixture, with a behaviour test that
turns the flag off; the same behaviour test was run against the ungated fixture and failed. So a
golden file can't encode a rewrite that doesn't work.

## D-010 The demo app is Glas v0.1.0 (2026-11-09)

Glas is a real Go app (route tables, a registrar, an injected `LookupEnv`), owned by the owner and
EloRSL. Its end-to-end scripts run only with a checkout (`FLAGWIRE_GLAS_DIR`), so this repository
holds no Glas code. Where the resulting pull request goes is open (Q2).

## D-011 Comparisons, if any, use the owner's Claude subscription (2026-11-09)

The course's class model (dingo) is not used. An optional reference run redoes a slice with a
frontier model through Claude Code on the owner's subscription, on a throwaway branch.

## D-012 Vendor SDKs are detected from syntax, for v5 and v6 of Unleash and v6 and v7 of LaunchDarkly (2026-11-09)

Apps that already use a flag vendor often don't type-check in a fresh checkout (private modules,
missing `go.sum`). Detection by import path and method name works anyway. Unleash's docs show both
`unleash-go-sdk/v5` and `/v6` in use in 2026.

## D-013 The coding model runs with a 64K context (2026-11-26)

Measured on the owner's PC: at 65536 tokens the model fits on the GPU with 1.1 GB to spare, and
short prompts keep about 30 tok/s, but a 13K-token prompt drops from about 30 tok/s (at 32K) to
about 20. 64K is chosen anyway: an OpenCode session holds OpenCode's own instructions, the slice's
docs and tests, source files, test output and the model's kept reasoning, and at 32K it would have
to compact after a few rounds. The speed cost is a finding for the report, not a reason to stay
at 32K.

## D-014 OpenCode reaches LM Studio as a custom OpenAI-compatible provider (2026-11-26)

With the model declared under OpenCode V2's built-in `lmstudio` provider and the server's address
in `settings.baseURL`, OpenCode listed the model but failed to start it: "Route.model
(openai-compatible-chat) requires an endpoint baseURL". OpenCode's docs describe the built-in
provider only for models it discovers itself. `opencode.json` now declares a custom provider,
`lmstudio-pc`, with the OpenAI-compatible package, the endpoint, the credential and the model
together, as the docs show for a server of your own.

## D-015 The provider lives in the owner's global OpenCode config (2026-11-26)

With `"baseURL": "{env:LM_BASE_URL}"` in the repository's `opencode.json`, OpenCode still started
the model without an address, while the same provider with the address typed out worked. So the
`lmstudio-pc` provider (D-014), with the address typed out and the token taken from
`LM_API_TOKEN` through `env`, is in `~/.config/opencode/opencode.json` on the owner's Mac, and the
repository's `opencode.json` keeps only the model choice and the permissions. The tailnet's name
stays out of this public repository. Global and repository configs merge; the repository's wins
where both set the same field, which is why the provider is defined in one place only.

## D-016 The KV cache is quantised to Q8_0 (2026-11-26)

At 64K with a 16-bit cache the model needed more than the card's 16 GB: with other apps open,
3.0 GB went to shared memory (system RAM, read over PCIe); with them closed, still 1.9 GB. That is
why long prompts ran at 20 tok/s (D-013). With the K and V caches at Q8_0 the cache is about half
the size, shared memory stays at the 0.1 to 0.2 GB baseline, and both short prompts and a
13K-token prompt run at about 30 tok/s. Q8_0 keeps the cache close to full precision; it is a
pin in `docs/STACK.md`, and a suspect if late, long-context answers in sessions go wrong.
Other GPU apps on the PC stay closed during sessions, since anything using video memory pushes
the cache out again.

## D-017 Glas gets a draft pull request, reviewed by EloRSL (2026-11-26)

The demo's pull request goes to Glas itself, as a draft. EloRSL reviews it as every
Glas pull request is reviewed, and it is merged only if both owners want it, after Glas's own assignment
deadlines. Glas's rules apply to it: a `LICENSES.md` entry for the OpenFeature Go SDK and Glas's
`make check` passing. A real review is stronger evidence for the demo than a branch nobody reads.
EloRSL agreed. This answers Q2.

## D-018 S0 counts routes from syntax until S3 (2026-11-30)

`cli/standard` runs `scan --dir shop` and expects `Candidates (7)`, so S0 needed some route
detection, though the S0 card names only the CLI skeleton. The agent added `internal/scan` with a
syntactic count: every `.HandleFunc` or `.Handle` call whose first argument is a string literal
shaped like a spec 6.3.2 pattern, whatever the receiver. Its report prints the three headings,
with Toggles and Flags in use always empty. It is accepted as a placeholder, not as the detection
spec 6.3 describes. S2 (typed loading, toggles) and S3 (routes, with registrars and route tables)
replace it, and their reviews check that it is gone.

## D-019 Measurements come from the export and git; the agent's account is checked (2026-11-30)

The sanitised export has every step's timings and token counts (Q8), so the "Measurements" fields
are computed from it, not read off the OpenCode screen: duration, tokens, tool calls and failures,
compactions, cut-off responses, waits, and generation speed against context size. It has no
commands or text. For those, the review uses the owner's copy of the chat, and it checks the code
itself in git: each commit's tests, the locked files' hashes, CI. The agent's Result is a claim to
check, not evidence. In S0 its fixes were right but two of its explanations were wrong: it blamed
Go 1.27 for `CommentGroup.Text` being a method, which it has always been, and said a package doc
comment isn't in `File.Comments`, which it is. The report quotes the reviewed Verdict, not the
agent's explanations.

## D-020 The agent keeps its web tools, and every use is counted (2026-11-30)

OpenCode v2.4.1 gives the agent more tools than the plan assumed: `websearch`, `webfetch`,
`subagent`, `question`, `execute`, `generate_image` and `generate_video`, besides the file and shell
tools, and the `"*"` rule in `opencode.json` allows them all. It used none in S0. They stay
allowed. Reading documentation doesn't change who writes the code, and denying them would be a
locked change for tools not yet used. Instead the review counts them: `docs/metrics/session_stats.py`
lists every use. If the agent starts a subagent, the child session is exported too. If the owner
answers a `question` call, the answer changes what the agent does, so it is logged as an
intervention. A `generate_image` or `generate_video` call is a `scope` failure. If web use turns
out to carry the work, for example code copied from a page, this is revisited.


## D-021 Background compaction stays on, and its waits are counted as summaries (2026-12-01)

OpenCode writes each compaction summary ahead of time (`compaction.background`, on by default
since OpenCode 2.3). On a 64K window the summary starts halfway between the first response after
the last compaction and the threshold (65,536 minus a buffer of at least 16K, so 49,152), and is
swapped in at the threshold, keeping everything since as it is. OpenCode does this so compaction
doesn't wait. With one prediction slot in LM Studio, the agent's next step waits instead, for as
long as the summary takes to write: every long wait in S0 and S1 (Q9). Turning it off
(`"compaction": {"background": false}` in the owner's global config) would save only the
summaries that are never applied, about 2 minutes in S1 and 7 in S0, since the applied ones would
be written anyway, at the threshold. It would also change what the agent sees after a compaction:
where the summary ends and how much is kept beside it. So it stays on, as in S0 and S1, and
`docs/metrics/session_stats.py` lists the summaries next to the waits. Revisit if summaries never
applied take more than about a tenth of a session.

## D-022 The review sees the agent's shell commands (2026-12-01)

The sanitised export redacts tool inputs, and OpenCode's copied chat folds commands ("+2
commands"), so neither shows whether `make check` passed right before each commit, or how its
result was tested: one of the "skipped checks" a review looks for. From S2 the owner also runs
`opencode session export <id>` without `--sanitize` into a folder outside the repository, runs
`python3 docs/metrics/session_stats.py <that file> --commands`, checks the list for the token and
the tailnet's name (both counts must be 0), and pastes the list into the review chat. The
unsanitised export holds the reasoning, file contents and local paths; it and the list never
enter the repository.

## D-023 The agent keeps its own notes; compaction summaries are only an outline (2026-12-01)

S2 lost 94 minutes before any code, and the cause was memory, not skill. After every compaction
the agent re-read the spec, the tests and the fixtures ("since this is a new context window, I
should verify"); details it had once recorded dropped out of later summaries (the JSON shape of a
read); and every summary after the nudge named a "next move" already done. The lag is built into
OpenCode: the last stretch of conversation is kept beside the summary rather than in it (the
background summary starts halfway to the threshold; without it `compaction.keep.tokens`, 15,000,
stays out), so turning background compaction off would not make summaries current, and D-021
stands. OpenCode documents no way to change the summary prompt, only which model writes it. So
the agent writes its own state down. `AGENTS.md` now has it keep "Notes" in its session file
(facts with their source, decisions, what is done and committed, the next step), read them with
`git status` and `git log` after a compaction, and trust them; write code straight into files;
read spec sections by line range; and plan only the current test (INT-002). One lesson came from
the S2 nudge: a blanket ban on re-reading made the agent guess a detail it no longer had and set
off a repetition loop, so the rule allows one narrow lookup, recorded in the notes. S3 is the first
session under it; its review compares reads, re-reads and time to first code with S2.

## D-024 The output cap goes to 16,384 tokens (2026-12-01)

A response stops at the cap. Ten were cut in S0 to S2, seven in S2 alone (about 35 minutes of
generation): designs and code written out in reasoning, one `write` cut in the middle of a file,
and in S0 a compaction summary. The cap doesn't change when compaction comes: OpenCode keeps a
buffer of at least 16K below the 64K window, and an output allowance up to that size changes
nothing, so the threshold stays at about 49K. `AGENTS.md` tells the agent not to write code in its
reasoning (D-023); the higher cap is the safety net for when it does. The owner sets
`limit.output` in his global OpenCode config (INT-003). This answers Q10.

## D-025 The two-hour limit can stretch to three while work is landing (2026-12-01)

S2 needed 3 h 54 min and finished; stopping at two hours would have left the slice half done. The
limit stays as the point where the owner decides: if the agent has committed in the last 30
minutes, the session may go on to three hours; otherwise it stops. The extension is noted in the
session file's "Why it ended". A loop (about 15 minutes without progress) still stops it at any
time.

## D-026 The reasoning effort goes from xhigh to low (2026-12-02)

A first attempt at S3 on 2026-12-02 wrote no code in about three hours and was discarded (D-030).
Qwen3.8's chat template reads a `reasoning_effort` variable that defaults to `xhigh`, and at that
level it adds to the prompt: "Please think carefully through the task, validate key assumptions,
consider plausible alternatives, and prioritize correctness". Nothing in the recorded set-up sets
the variable (`docs/STACK.md` has only "LM Studio's defaults"), so S0 to S2 and the attempt most
likely ran at xhigh; the owner confirms this in LM Studio when he changes it (INT-008). The attempt
did what that sentence asks. It validated one assumption, how `route:GET /static/` and `route:GET
/{$}` sort, at least six times, flipping between right and wrong, and listed alternative collations
in a 9 min 45 s thought that repeated one paragraph 13 times until it was cut off mid-sentence, most
likely at the output cap. Running a five-line Go program settles the question: byte order, as spec
6.3.4 says, since `{` (0x7B) comes after `s` (0x73). At `low` the template says instead: "Keep your
thinking brief and focused, moving directly to the conclusion without unnecessary elaboration";
`medium` adds nothing. From the restarted S3 the effort is `low`. If tests then need more attempts
than in earlier slices for lack of care, the next step is `medium`, not back to xhigh. The
template's other default, `preserve_thinking` (true), changes nothing here: set to false, it still
keeps the reasoning of every step after the last user message, and an agent session has only one
(Q12).

## D-027 OpenCode's summary prompt sends the agent back to the files; a fix is kept in reserve (2026-12-02)

D-023 said OpenCode offers no way to change the summary prompt. Its documentation doesn't, but its
plugin API does: OpenCode 2.4.1 runs a `compaction` hook before each summary, and a plugin can add
to the request or supply the checkpoint itself. The source also shows why the agent re-reads after
every compaction. The summary prompt tells the model it is "fine to leave out information the next
agent can recover from the code or the files listed above" and to list up to 15 such files. And the
recent conversation kept beside the summary cuts every tool output to 1,250 characters and drops the
reasoning. So each checkpoint hands the agent a reading list and only the first lines of what it had
read. In the discarded attempt a summary also turned a wrong conclusion into a decision: 'Supersedes
earlier "sort by id byte-wise" decision — that was wrong'.

A plugin that builds each checkpoint from the agent's Notes, the owner's messages and git, and
reminds the agent when `src/` or its Notes stand still, was written and tested outside OpenCode, but
it is not used yet: the restarted S3 changes only the reasoning effort (D-026) and `AGENTS.md`
(D-028), so their effect can be seen on its own. Background compaction stays on (D-021). The plugin
comes in, after a smoke test, if the restarted S3 has no change under `src/` 30 minutes in, or goes
back to re-reading the tests and fixtures after its compactions.

## D-028 AGENTS.md puts code first (2026-12-02)

The discarded attempt broke the rules INT-002 added while quoting them. Its Notes stayed empty
through four summaries that each said they "must be filled as work proceeds". It read all three
tests and both fixtures before any code, though AGENTS.md said to plan only the current test. More
words would not have helped, so the new AGENTS.md changes what comes first:

- three rules at the top: code first; settle a question by running something, not by thinking;
  the Notes are the memory that survives a compaction intact;
- a fixed order that reaches the first edit after reading the basic test, its fixture and the
  files to change, and leaves the standard and advanced tests closed until basic passes;
- a "Settled" line in the Notes for questions already answered;
- after a compaction: the session file, `git status` and `git log`, then an edit, a write or a test
  run as the next tool call.

Everything else is unchanged.

## D-029 A nudge never offers a check (2026-12-02)

Both nudges in the discarded attempt offered the agent a last round of checks ("do one last pass of
checks … or start writing now"; "do whats left from those checks one last time"), and both times it
took the offer. After the first it thought for 7.5 minutes and read three more files. After the
second it planned five more reads and repeated a 35-line plan at least six times in one thought.
INT-001's nudge in S2 offered no checking, and code came within 22 minutes. A nudge names one action
and the test it is for, and says what not to do. The owner's standard text: "Stop reading. Write the
code for `<feature>/basic` now with the write tool, then `make build` and `make test
T=<feature>/basic`. Don't open the spec, the tests or the fixtures unless a failure points to a
line."

## D-030 The failed S3 attempt is discarded and S3 starts again (2026-12-02)

The attempt of 2026-12-02 committed nothing and changed nothing in `src/`, so there is nothing to
revert: S3 starts again from `68b1a02` under the set-up of D-026 and D-028, and its first session is
S3-1 again. The attempt gets no session file and no Measurements; its sanitised export stays in
`docs/sessions/exports/` as the evidence for INT-004 to INT-006 and D-026 to D-029, and its
interventions count toward S3.

## D-031 The second S3 start is discarded too (2026-12-04)

S3 started again on 2026-12-04 at reasoning effort `low` (D-026), with the code-first `AGENTS.md`
(D-028) and Qwen's thinking-mode sampling values (INT-009). In about three hours it wrote one file,
its session file, about 40 minutes in, and never changed it again. It wrote no code and made no
commits. It compacted 8 times, thought for more than 2 minutes 15 times (about 80 minutes in all,
the longest 10 min 12 s), and read the `src/` files it meant to change in full six times.

About 40 minutes in it ran a Go program that showed plain byte order of the ids matches both golden
files, and wrote that under "Settled". It then reopened the question at least seven more times,
including straight after both of the owner's nudges, each time reading `/{$}` as if `$` came right
after `/`. The plan it ended on was a custom "letters before symbols" comparator: it passes these
two golden files, but it isn't the order spec 6.3.4 asks for. Each nudge (INT-010, INT-011) got
agreement and then more reading: "The user is right. I should just write the code now", and in the
same thought a read it called "justified"; after the second, eight reads. After compactions it
justified its re-reads, the tests and fixtures among them, with the `AGENTS.md` sentence that
allowed "one detail your Notes don't have" with "one narrow command".

There was no word-for-word looping this time (the first attempt repeated one paragraph 13 times):
the sampling change fixed that. What repeated was the same question and the same files across
compactions, which a repeat penalty can't reach, so sampling stays as it is.

The owner stopped the session and discarded it without an export (INT-012): this decision and
INT-010 to INT-012 are its record. S3 starts again from the commit that adds D-031 to D-033, and its
first session is S3-1 again.

## D-032 Thinking is capped, old thinking is dropped, and the harness comes in (2026-12-04)

Effort `low` shortened the curl check (INT-008) but not the agent's thinking: at about 25 tokens a
second, its 5- to 10-minute thoughts were 7,000 to 15,000 tokens each. OpenCode sends every earlier
step's reasoning back and the template keeps it (Q12), so two such thoughts filled most of the room
between compactions. Each compaction lost the files it had read, it read them again, thought again,
and compacted again before it wrote anything. D-027's trigger for the plugin (no change under `src/`
30 minutes in) was met. From the third start of S3:

- LM Studio's reasoning budget for the model is 4,096 tokens (about 2½ to 3 minutes at this speed).
  At the limit, llama.cpp inserts the budget message and closes the thinking, so every step ends
  in an answer or a tool call. The message asks for one action (INT-014, `docs/STACK.md`).
- The harness plugin of D-027 is in, with `STRIP_OLD_REASONING` on: each request keeps the reasoning
  of the last two steps only (Q12). Checkpoints are built from the agent's Notes, and the plugin
  reminds the agent when `src/` hasn't changed for 20 minutes or its Notes for 15. Background
  compaction is off (`opencode.json`), so the checkpoint is made at the threshold from the latest
  Notes; this supersedes D-021. `.opencode/` is locked and the agent may not edit it.
- `AGENTS.md` loses the "one narrow command" exception. After a checkpoint the spec, the tests and
  the fixtures stay closed unless a failing test's output names a line, and a `src/` file is read
  only in the call before the one that changes it. A line in "Reasoning" tells the agent its
  thinking is cut off after about 4,000 tokens, so it plans only its next tool call.

These change several things at once, so the review can't say which one helped. With the sprint
milestone due on 13 December and 9 of 56 tests passing, that is accepted. If nothing under `src/`
has changed 45 minutes into the session, the owner stops it without a nudge, and the model is
decided before S3 is tried again.

## D-033 OpenCode's reasoning variant doesn't reach this model (2026-12-04)

When the owner switched OpenCode's reasoning variant to `low` during the second start, LM Studio's
log warned that the model supports only the settings on and off. LM Studio lists per model which
reasoning settings its API accepts (`capabilities.reasoning.allowed_options` in `GET
/api/v1/models`), and for this GGUF that is off and on, so a `low` in the request does nothing. The
effort comes only from the chat template's default, which INT-008 set to `low`, and the prompt
shrinking from 77 to 65 tokens in that check shows the low text is in the prompt. OpenCode stays on
its default variant, which sends no effort; the check in `docs/STACK.md` now also prints the allowed
options.

## D-034 A test pins the byte order of ids (2026-12-04)

The comparator the second S3 start ended on (D-031), method first and then path with letters before
symbols, reproduces all 10 ordered id lists in the suite, so it would have passed every script while
sorting differently from what the spec means. Spec 6.3.4 said only "sorted by `id`". The lists never
put `-`, `_` or `$` where another id has a letter or digit, which is the only place byte order and
"letters first" differ.

Spec 6.3.4 now says byte order (Go's `<` on strings), and 9.4 says strings sort in byte order.
`scan-routes/basic-servemux` gains a four-route module of its own whose ids sort as `/_health`,
`/health`, `/v-legacy/items`, `/v1/items` in byte order and differently with letters first. It was
checked against stand-in binaries: byte order passes, letters first fails at `candidates[0].id`. No
`scan-routes` script had passed, so no score history changes, and the count stays at 56. The new
step also gives the agent a test run for the question it reopened at least seven times.

## D-035 AGENTS.md says where the harness's lines come from (2026-12-04)

In the owner's smoke test of the harness, the agent copied its two reminders as asked, but first
asked itself whether they were a prompt injection, since they are orders inside a tool result and
nothing in `AGENTS.md` mentioned them. In a session it might discount them for that reason.
`AGENTS.md` now says that lines starting with `[flagwire harness]` come from the project's plugin,
set up by the owner, and are to be acted on. The smoke test otherwise passed: the plugin loaded,
added both reminders, dropped the reasoning of an older step, and built the checkpoint from the
session file's Notes, with the owner's messages, which the agent then quoted.

## D-036 After S3: init creates `.flagwire/`, and the spec closes the gaps the next slices would hit (2026-12-05)

`scan-routes/advanced-route-tables` runs `init`, then `scan`, and expects `.flagwire/scan.json`.
Spec 6.3 writes it only when `.flagwire/` exists, and 6.2 never said that `init` creates the
directory. The agent worked out the only reading that fits both (`init` creates it, `scan` keeps its
rule) in about 13 minutes of reading. Spec 5.3 and 6.2 now say so, and that `propose`, `apply` and
`adopt` create the directory again when it is missing, since a fresh clone has none.

The same review read the spec against every tier 1 script still to pass and fixed what would send
the agent guessing:

- 6.3 and 6.3.3: the flags package is never reported, but its `const` declarations are read to
  resolve `flags.Admin`. Its files are generated, so without this the two rules read as a
  contradiction. Without `flagwire.toml` there is no flags package and no `flagwire` uses.
- 6.4: the slug rules in the order they must run (camelCase split first, then lower case), with
  what counts as a camelCase boundary; every key in the suite comes out right. `/{$}` is left out
  because it contains `{`.
- 6.5: a `main` package with a gated site of its own also gets `flags.Setup()`
  (`apply/advanced-registrar-idempotent`), and `added flags.Setup() to <path>` is an exact line, as
  three scripts expect.
- The spec's preface and `AGENTS.md` said different things about a test the spec doesn't cover
  (report it in `OPEN_QUESTIONS.md`, or note it in `STATUS.md` and work on something else). Both now
  say: the test decides, make it pass without changing it, and note the gap in `STATUS.md`.
- `AGENTS.md` step 7: commit every `src/` file `make check` just checked. S3's first code commit
  left out the rewritten unit test, so that commit doesn't pass `go vet` on its own.
- `PLAN.md`: S4 names 6.3.4 too (sorting and the plain listing), and S6, which has no acceptance
  test of its own, says what "the test" is in `AGENTS.md`'s steps: unit tests that render the
  golden flags packages.

None of these changes what a passing test needs. INT-019.

## D-037 The harness stops dropping old reasoning (2026-12-05)

In S3 the first-token wait grew with the conversation: about 2 to 9 seconds for the first three
steps after the start and after each checkpoint, then roughly one more second per 400 to 450 tokens
of conversation since that point, up to 75 seconds at 49K. Its median was 34.5 s (42.4 s above 35K
of context), against 2.5 to 3.6 s in S0 to S2 and 5.3 s in the first S3 attempt; in all, 77 of the
session's 147 minutes went to waiting for a first token, where a working prompt cache would have
needed about 10. The pattern matches the harness's `STRIP_OLD_REASONING` (D-032): from the third
step after each reset, every request has an earlier assistant message changed, and LM Studio
processed everything after the first changed message again. Why the cut lands at the oldest
stripped message and not the newest is not known (OpenCode rebuilding the messages the plugin
marks, or a model whose cache can't be partly reused); the cost is measured either way.

What stripping bought is smaller: compactions came every 29 minutes instead of S2's 17, but the
reasoning budget (4,096) and effort `low` also shrank the thinking (66% of generated tokens against
77%), so not all of that is stripping's. From S4, `STRIP_OLD_REASONING` is false: the conversation
only grows, as in S0 to S2, and the checkpoints from the Notes, the reminders and the budget stay.
The S4 review compares the waits and how often compactions come. If compactions come too often,
the next thing to try is stripping in rare batches (for example once the kept reasoning passes
10K), which breaks the cache once per batch instead of at every step. This answers Q12. INT-020.

## D-038 The harness says when git is ahead of the Notes' Next step (2026-12-06)

S4 confirmed D-037: with the old reasoning kept, first-token waits fell to 7.7 of the session's 59
minutes (median 2.2 s, against S3's 77 of 147 and 34.5 s). Compactions came every 15 minutes
instead of 29, which cost little: three of the four were checkpoints from the Notes, made at once.
D-037's fallback, stripping in batches, isn't needed.

What the checkpoints carried was the problem. The Notes' "Next step" was written at 11:28 from
OpenCode's first summary (its "Next Move" list) and didn't change until 12:10. The 11:55 checkpoint
gave it as the step to continue from with five files under `src/` already changed, and the 12:09 one
next to "Done and committed: (none yet)" with two of the session's commits in its own `git log`.
Both times the agent worked it out from git, in about 2 minutes, but the checkpoint's own line told
it to continue from a step that was done. `AGENTS.md` step 7 already asks for the Notes to be updated
after each commit; nothing checked it.

From S5 the plugin (INT-021):

- remembers when the Notes' "Next step" last changed (a `### Next step` heading or a `- Next step:`
  line);
- at a checkpoint, when a commit under `src/` from this session isn't named by its id anywhere in
  the session file, or `src/` changed after "Next step" did, adds a last section, "Git is ahead of
  your Next step", with those commits and `git status` lines, and its first line asks for "Done and
  committed" and "Next step" to be brought up to date first. Otherwise the checkpoint reads exactly
  as before;
- after a commit under `src/` that the session file doesn't name, adds a reminder to the next tool
  result: add it with its id and rewrite "Next step". It stops once the id is in the file. Commits
  that touch only `docs/` don't count, so the session file's own commit doesn't trigger it.

It also fixes a bug the code reminder had from the start: the plugin trimmed git's output, so the
first line of `git status --porcelain` lost its leading space and that file was ignored. Checked in a
scratch repository with a stub of OpenCode's plugin API under Node 22 (fresh Notes, an uncommitted
change, a commit and its reminder, Notes brought up to date, an edit elsewhere in the Notes) and the
"Next step" parser on the S4 file and the template. OpenCode itself can't run in the review's
sandbox; the plugin's log line `checkpoint: ... git ahead of Next step` shows it working in S5.

Not changed, and watched in S5: S4's first compaction came 9 minutes in, after 22 reads and before
any Notes, so it was OpenCode's summary, and 18 more reads followed it. If S5's first compaction
again comes before the Notes, the next candidate is an earlier Notes reminder while the session file
is still the template.

## D-039 S4's two defects go to the slices where they first matter (2026-12-06)

The S4 review found two defects in `scan` that no locked test reaches (Q15): a panic when a file
that imports the flags package calls `Enabled`, `Gate` or `GateFunc` on anything but the package's
name, and vendor SDKs matched by any import path containing their name. The owner chose to have the
agent fix them rather than the reviewing model, so no `fix` intervention touches `src/`. The spec
and the plan carry them as a supplement:

- Spec 6.3.3 now says outright what it implied: import paths match exactly (with the three
  near-misses the review's probe reported), and only a call on the flags package's own name is a
  `flagwire` use; anything else is skipped and the scan goes on.
- The S7 card (`apply`) carries the crash fix: `apply` is the first step that puts the flags import
  into files next to other code, and its preconditions scan. The S10 card (`status`) carries the
  import paths: `status` counts `openfeature` uses, so a look-alike path would turn up as
  undeclared flags. Each card names 6.3.3 and says what "the test" is for the fix, a unit test in
  `src/`, as S6's card does for a slice without scripts, and asks for the fix before the slice's
  own scripts.

No acceptance script changes, so the count stays at 56 and no score moves. Each review of S7 and
S10 checks the fix with the probes of the S4 review. INT-022.

## D-040 A checkpoint uses only the session's own file, and Notes are asked for early (2026-12-06)

The first S5 start began at 12:51:45, a minute or so after the owner pulled the S4 review and pushed
the ratchet, and compacted at 12:57:13. The agent hadn't copied the template yet: it had read the
card, spec 6.4, 6.3.4 and 5.3, the basic script, the `shop` fixture and nine `src/` files first
(`AGENTS.md` puts the session file at step 3, before the script). The plugin takes as the session's
file the newest one changed since a minute before the session started, and the S4 file qualified,
because the pull had just rewritten it with the review. So the checkpoint gave the agent S4's Plan
and Notes and told it to continue from S4's next step ("Update `docs/STATUS.md`: S4 done"), in place
of the S5 reading it had done. From the owner's message in the checkpoint it worked out that it was
to do S5 and began reading the card again; the owner stopped it at 6 minutes (INT-023). The rule
dates from D-032; it took a pull of the previous session file right before a session and a first
compaction before the new session file to show. D-038's change played no part: there were no
commits. The start wrote and committed nothing and is discarded, as the S3 attempts were (D-030,
D-031); its export is `ses_db4cde325ffe2oMM6CbaJaJod1` (`7fff39e`).

The fix was sent as a bundle on top of `5b0e109`, with steps that had the owner commit that export
first. `git pull --ff-only` can't fast-forward across a commit the bundle doesn't have, so the fix
never reached the repository (the reviewing model's mistake in the order of the steps), and the
second S5 start ran with D-038's plugin. It came to no harm: its checkpoints named the S5 file,
because nothing had rewritten an older session file in the minute before it started, and it wrote
Notes 7.5 minutes in, before its first compaction at 12. The race stays as long as the rule does:
every review rewrites the last session file, and a session started within a minute of pulling it
takes that file as its own.

From S6, landing with the S5 review (INT-024):

- A session file counts as the session's only if git shows it new or changed in the work tree, or
  committed after the session started. Until there is one, OpenCode writes its own summary, as the
  plugin already did for "no session file".
- The reminders for a missing session file and for a session file without Notes come 3 minutes
  after the start (the first was due at 15, the second didn't exist), and say that the first
  checkpoint, often 6 to 12 minutes in, is built from those Notes. S4's first compaction (9
  minutes) and the first S5 start's (6) came before any Notes; the second S5 start's didn't, but
  only because of how that start went.

Checked in a scratch repository with a stub of OpenCode's plugin API under Node 22: the plugin as
the second S5 start ran it takes a freshly pulled, committed session file as a new session's; the
changed one doesn't, takes the new file, also after the agent commits it; with the smoke-test
thresholds, no file gives the copy reminder, a template gives the Notes reminder and filled Notes
give neither; D-038's checks (a plain checkpoint, "Git is ahead" for a change under `src/`, the
commit reminder until the id is named) pass on both versions. The owner checks that the commit is in
`git log` before S6 starts.

## D-041 After a checkpoint, the spec section the Notes cite may be read once more (2026-12-06)

Q14, decided after S5 as planned. Three sessions lost a spec fact at a compaction and filled the gap
with a guess no test caught: S2 a JSON shape (INT-001), S4 the vendor import paths (Q15), and S5 the
rule for plain `propose`. At 13:09 S5's reasoning quoted 6.4 ("without a model configured ... or
with `--no-llm`, it uses the heuristic"); the Notes written at 13:12 kept the document's shape and
the toggle rules but not that. After the 13:17 checkpoint, deciding what `propose` without
`--no-llm` does, it spent much of a 3:13 thought on whether "don't open the spec again" allowed one
grep of 6.4, held to it, and made the command fail. The `propose-llm` scripts then failed on that
very point; it put them down to a later slice. A one-time read of 50 lines it already cited would
have settled it.

The rule only bans the reading; it doesn't bring the fact back. From S6 (INT-025), `AGENTS.md` and
the checkpoint say: the tests and fixtures stay closed unless a failing test names a line; when the
next step needs a spec rule the Notes don't have, the agent reads the spec section its Notes cite,
by its line range, once after each checkpoint, and adds the rule to its Notes, with its lines, in the
very next call; it never guesses a rule the spec states. The Notes' facts now name the spec's rules
for the slice, defaults and lists included, with line numbers. What keeps this from S3's loops
(D-031), whose exception was open-ended: it is the spec only, a section already cited, once, and
it has to end in a Notes edit. The S6 review counts the spec reads after each checkpoint and
whether each was followed by that edit; if they repeat, or turn into reading for its own sake, the
exception goes.

## D-042 S5's plain-`propose` defect goes to S7, and empty keys are a question (2026-12-06)

As D-039 did for S4's defects, and with the owner's choice there (the agent fixes them, not the
reviewing model): plain `flagwire propose` exits 1 in a module with no model configured, where 6.4
says it uses the heuristic. No tier-1 script runs it without `--no-llm`, so no score moves. It
first matters in S7: `apply`'s own error (`unknown feature "admin"; run flagwire propose`) sends
people there. The S7 card carries the fix, after S4's, with a unit test as "the test": `propose`
without `--no-llm` in an initialised module with no model gives exit 0 and the same document as with
`--no-llm`. With a model configured, the model path stays tier 2 (7.3). The spec needs no change.
INT-026.

The review's probe also found a gap in 6.4 itself: a segment or toggle name with no letters or
digits left after the rules (`/_/x`, `FF_`) slugs to an empty key, and the heuristic proposes a
feature called `""`. That is Q16, for the owner.

## D-043 Scratch copies of fixtures may go in a temp folder (2026-12-07)

S4's and S5's agents both ran `scan` on a copy of a fixture made outside the repository: S4 in
`/tmp/fw-shop` and `/tmp/fw-shop2` (about 11:52, with a test file moved to `/tmp` at 12:08), S5 in
OpenCode's own temporary directory under the Mac's per-user temp folder (13:09). `opencode.json`
asks before any path outside the repository, so OpenCode asked each time, and the owner allowed it
against his routine's "deny writes outside it". The reviews recorded the writes as unreported and
against the routine; the owner has since confirmed the prompts and his answers.

A copy outside the repository is the right place for this. Inside it, the copy would show up in
`git status` and in the harness's checks, and under `tests/` or `src/` it would meet the lock or
`make check`. From S6, step 5 of the owner's session routine reads: answer permission prompts
(allow reads outside the repo and writes in a temp folder for scratch copies of fixtures, deny other
writes outside it, deny `git push`) and note each. `opencode.json` doesn't change: the prompt stays,
so each such write is still seen and noted. Answering a permission prompt isn't an intervention
(`docs/INTERVENTIONS.md`), so none is logged; each review lists the prompts and what was written.

## D-044 Keys that can't name a constant are refused, line breaks become spaces, empty keys are left out (2026-12-07)

The S6 review ran the generator (`internal/gen` at `40a635b`) on manifests the golden cases miss.
On well-formed input it follows section 8 (the S6 session file's Verdict). It also showed three
gaps in the spec:

- A key whose constant isn't a Go identifier: `2fa` (6.4's heuristic proposes it for a `/2fa`
  route), `""` (Q16), `beta.v2`. `RenderFlagsGo` returns gofmt's syntax error
  (`16:2: expected 'IDENT', found 2`), which `apply` would have printed as it is.
- Two keys with one constant: `qr-code` and `qrCode`, `beta-2` and `beta2`. gofmt doesn't notice,
  and the package doesn't compile. The heuristic can make the second pair (a toggle `BETA2`, a
  route `/beta-2`); a hand-written manifest (5.2 keeps flags flagwire didn't create) can make both.
- A description with a line break: the next line lands in the `const` block as code
  (`"x\nAdmin2 = \"y\""` adds a constant `Admin2`, with no error). JSON allows line breaks, 7.3
  doesn't constrain the model's descriptions, and people edit the manifest.

The owner chose, from the review's options:

- Section 8: every key of the manifest, as the command will leave it, names an exported Go
  identifier, and no two keys name the same constant. `apply`, `adopt` and `provider add` check
  this with their preconditions, before any change, and exit 2 with one of two fixed messages for
  the first key that fails, in byte order. 6.5's precondition 2 points there. `2fa` stays a
  proposal; `apply --key KEY --candidate ID...` gates its routes under a key of the user's choosing.
- 8.1: each line break in a description becomes a space in the comment.
- 6.4 rule 4: a feature whose key is empty is left out (Q16, answered).

No locked script has such a key or description (their keys are `admin`, `banner-text`, `catalog`,
`dark-mode`, `fast-path`, `old-banner`, `recommendations` and the `x` of `apply --key x`), so no test
changes and no score moves. As with D-039 and D-042, the agent writes the code: the S7 card carries
the three rules after S4's and S5's fixes, each with a unit test as "the test", before the `apply`
scripts. INT-027.

## D-045 `execute` stays allowed after its first use (2026-12-07)

At 10:47:02 in S6 the agent called OpenCode's `execute` tool, the first call in any session:
JavaScript that imports `child_process` and runs `bash -lc` with a command, here the dump of the
golden `const` and `envNames` blocks it then ran through the shell tool at 10:48:55. The sanitised
export keeps neither its input in full nor its output. D-020 left `execute` allowed and counted
along with the web tools. Unlike them it can run commands, so `opencode.json`'s shell rules (the
denies on `FLAGWIRE_ALLOW_LOCKED_EDIT`, `--no-verify`, `core.hooksPath` and `lock update`, the asks
on `git push`, `git reset --hard` and `rm -rf`) and its edit deny on `tests/*` don't reach it.

The owner keeps D-020 as it is: allowed and counted. The locked files are still guarded by the
pre-commit hook, `make check`'s lock verify, CI's lock audit and each review's look at
`tests/SHA256SUMS`; those find a changed locked file after the fact, and nothing would stop a push.
`docs/metrics/session_stats.py` left `execute` out of its D-020 line ("none of websearch, ...")
though D-020 names it; from S7 it counts it there. Each review reads every `execute` call in the
unsanitised export: what it ran and what came back.

## D-046 The reasoning budget message names the Notes edit (2026-12-07)

The S6 review's one change for S7. LM Studio's budget message (D-032, INT-014) closes each thought
that reaches 4,096 tokens with "Time is up. I'll act now with one tool call: write the code for the
current test, or run the test." Three S6 thoughts ended that way. The third (10:59:39) followed the
one spec read D-041 allows after a checkpoint (10:59:31, the section the Notes cite); it planned
the Notes edit D-041 asks for in the next call, the message cut it, and the next call wrote the
three templates (11:02:05). The rule's text was in the committed templates, so nothing was lost. In
S7, whose 6.5 steps and messages have to survive several checkpoints, the same cut would lose them,
which is how S2, S4 and S5 came to guess. The message also pulls against "update Notes after every
test run": the Notes weren't updated after the 11:09:49 `make score`, the 11:11 checkpoint gave
"run `make score` once" as the next step, and it ran again (two rows for `40a635b`).

From S7 the message reads: "Time is up. I'll act now with one tool call: the Notes edit that is
due, if one is; else write the code for the current test, or run the test." The owner sets it in
the Load tab and checks it as `docs/STACK.md` says. The S7 review looks at what follows each cut:
the Notes edit when one is due (after a spec read after a checkpoint, a test run or a commit), and
whether Notes edits start to crowd out code. INT-028.

## D-047 S7 is split into six slices after S7-1 went round in circles (2026-12-07)

S7-1 ran for more than four hours, about two of them with the owner away. From his copy of the
chat (the export and the harness log come with the S7a review): it committed the four items the S7
card carried within its first five stretches between checkpoints (`91152a8`, `0dd6ee6`,
`6161c71`, `79131bc`), each after `make check`. Then `apply`. Four stretches went on reading
scripts, fixtures and golden files; then one 984-line `apply.go`, designed over several long
thoughts, was written in a single call. For about two hours after that it never built the file:
it read it back, audited it in its reasoning, wrote and deleted a probe test, moved the draft
into OpenCode's temp folder (which asked for permission and waited for the owner), and wrote a new
one of about 1,150 lines. Seven stretches in a row changed nothing under `src/` and ran nothing;
their checkpoints were nearly identical, each with the Next step "write new
src/internal/cli/apply.go (full flow), wire applyFlags into commands.go, make build, make test".
At about 4 h 20 min the owner wrote "apply.go is already written, proceed with the tests, do not
overthink" (INT-029); `make build` then showed compile errors, and he stopped the session
(INT-030). 23 checkpoints in all. The Notes grew from 6,700 to 17,000 characters, and the last
checkpoint cut them before "Next step".

Why: the step was bigger than a stretch. After a checkpoint the context holds about 15K tokens and
is replaced at 49K, so a stretch has about 34K. Reading 6.5 (3K), the draft (10K), the golden files
and fixtures, and thinking about the whole file filled it before the file was written, so each
checkpoint started the same step again. Nothing the agent read said so: `AGENTS.md` asks for short
thoughts but never says how small the context is, and the harness's reminders were about time, not
about what fits.

The S6 review shares the blame: it added three items to S7 and passed on a card that asked one
session for all of 6.5, a command of several hundred lines, after S6 had shown the model drafting
whole files in its reasoning. The carried items went well; `apply` would have failed without them.

The owner's choices: keep the four commits (the S7a review checks them against the spec), discard
the draft (kept outside the repository), and split S7 into six slices, each with one test: S7a the
preconditions (`apply/advanced-preconditions`), S7b gating sites and S7c `flags.Setup()` in main
(unit tests against the golden files, as S6 did), S7d `apply` without a commit
(`apply/standard-manual-candidates`), S7e the commit (`apply/basic-shop-admin`,
`apply/standard-route-tables`), S7f idempotence and `--json`
(`apply/advanced-registrar-idempotent`). The reasoning budget (4,096 tokens) and the context (64K)
stay: the budget cut only 9 thoughts in the session, and a larger context would spill out of the
card's 16 GB into shared memory (D-016). INT-031.

## D-048 The agent learns how small its context is, and the harness acts on stretches that make nothing (2026-12-07)

Four changes from S7-1 (D-047), the owner's choice:

- `AGENTS.md` gets "Your context is small": the numbers (about 15K after a checkpoint, replaced at
  49K, so about 34K per stretch; what a file read, a thought and a write cost) and what follows. A
  Next step fits in one stretch: at most about 150 lines of code, one build, or one test run and
  its fix. A new file starts as a skeleton that compiles. Build after every write to `src/`. Files
  stay under about 300 lines; long files are read by range; no file is designed whole in
  reasoning. Step 6 points there, and the Notes rule says what a checkpoint carries.
- Harness, stalled stretches: a stretch between two checkpoints in which nothing under `src/`
  changed and nothing was built or tested has made nothing. The next checkpoint says the Next step
  is too big and to split it, then write the first piece and build. After three such stretches in
  a row it says to fill in Result, update `docs/STATUS.md`, commit and end the session: the
  routine's "loops about 15 minutes without progress" stop, for when the owner is away. The first
  checkpoint never counts, nor one after Result is filled in.
- Harness, build reminder: when `src/` has changes that no build or test has seen for 5 minutes (a
  call matching `make build|test|check|unit` or `go build|test|vet`), each tool result carries
  "... changed N minutes ago, and nothing has built or tested it since. Run make build now".
  S7-1's draft waited about two hours.
- Harness, shorter Notes: a checkpoint carries at most 6,000 characters of Notes (was 16,000),
  always with "Done and committed" and "Next step", after the cut if the cut would drop them; while
  the Notes are longer, each tool result says so. S7-1's grew to 17,000 and its last checkpoint lost
  the Next step; S6's were 4,400.

The harness also recognises session files of lettered slices (`2026-12-08-S7a-1.md`); without that,
S7a's checkpoints would have fallen back to OpenCode's summaries. Checked outside OpenCode: the
plugin type-checks against a stub of OpenCode's plugin module, and a scratch repository driven
through its two hooks with the test thresholds gave a cut at 6,000 that kept "Done and committed"
and "Next step", stalled counts 1, 2 and 3 with their two texts, a reset after a `make build`, and
the build reminder before that build and not after. The owner runs the smoke test in OpenCode
before S7a. INT-032.

## D-049 Nothing in `opencode.json` asks (2026-12-07)

An unattended session must never wait for the owner. In S7-1 the agent moved its draft into
OpenCode's temp folder and copied a fixture there, both allowed by D-043, but OpenCode asked and
the session waited while the owner was away. From S7a every rule allows or denies. Paths outside
the repository are denied except the temp folders (`/tmp`, `/private/tmp`, `/private/var/folders`,
`/var/folders`) and the Go path (`/Users/*/go`, for module sources). `rm -rf` is denied except
under the temp folders. `git push` and `git reset --hard` are denied: the agent never needs them,
and the routine already denied the push. The agent gets a denial as an error and takes another
way (`go doc` for standard library sources, `rm -r`, `git checkout -- FILE`).

The temp-folder rule matches the whole command, so a chain like `rm -rf /tmp/x && rm -rf src`
would pass it; git keeps what is committed, and each review reads every command. Step 5 of the
owner's routine should meet no prompts now, and still notes any that come. This replaces the
prompts D-043 relied on. INT-033.

## D-050 S7's slices get a check each and one full review after S7f; what S7a's check found (2026-12-08)

The owner offered a review per S7 slice or one for all of S7. The reviewing model's choice: after
each slice, a check of the code against the card's spec sections, with probes, and a look for
gaming; every defect goes to the card of a later slice that touches the same code, with a unit
test as "the test" (as INT-022, INT-026 and INT-027 did). The Measurements and Verdicts of S7-1
and S7a to S7f, the harness-log questions (D-046, D-048) and the comparisons come in one review
after S7f, from the exports, the `.txt` command lists and the harness logs the owner keeps per
session in `~/flagwire-private/<slice>/`. Why: the slices are short (S7a took 37 minutes), the
measurement work is the same for each session, and the report compares the seven sessions as one
run of the split D-047 made.

S7a's check, from the owner's copy of the chat. Its commits (`22d0ec5`, `1b31c9d`) weren't on
GitHub yet, so the files were rebuilt from the chat's writes and edits on `e16fa47` and built with
Go 1.24.7 and a stand-in for `load.Load`, as in S3 to S6 (the Go proxy is blocked here); the full
review checks the real commits. `apply/advanced-preconditions` passes. Right, beyond the script:
the order of 6.5's preconditions; exit 4 before init; both of section 8's messages, the first
failing key in byte order including keys already in `flags.json` (`2fa` from a `/2fa` route,
`--key beta-2` against `beta2`); the dirty check with a staged file, a modified one and an
unignored `.flagwire/`; outside git with `--no-commit`; nothing changes on any refusal (the fresh
scan writes nothing); past the preconditions, `apply is not implemented yet` and exit 1; no
fixture name or expected value in `src/`. Five defects no locked test reaches, carried by INT-035:
the `--key` form refused when its key matches a toggles-only proposal; a `string` flag in
`flags.json` makes `apply` exit 1; the note joins toggle names with `, `; untracked files missed
under `status.showUntrackedFiles=no`; `--allow-dirty` lets `apply` run outside git without
`--no-commit`. The spec gaps it filled in without a question are Q17. Out of scope: an unused
`manifest.Write` (S7d's work, which drops what 5.2 keeps). The `--key` description (6.4 rule 5)
isn't done; S7d's test checks it, and its card now names the rule.

For the full review, from the chat: two of the three stretches before the first write read the
same files, and after each checkpoint the test script and the fixtures were opened again, which
`AGENTS.md` rules out. The second stretch ended with no Notes edit (its Notes at the checkpoint
were the first's, word for word), but D-048's stall rule didn't count it: it began with `make
test`, its Next step. A budget cut that named the Notes edit (D-046) was followed by a read and
then the checkpoint, so the edit never came. Six writes and edits came before the first build, which
failed on `fs.Func`'s argument order; the agent concluded that `fs.Func` doesn't exist and wrote a
`flag.Value`. `make score` ran four times at the end (three to read its table through `grep`),
probably leaving four rows for `22d0ec5`. The last checkpoint said "Git is ahead of your Next
step" with "26 minutes" in a 37-minute session, although the Notes named `22d0ec5`; the harness
log will show why. Good: unit tests for both new files, `make check` before each commit, files
under 300 lines (`apply.go` about 230), a wrong test name in `STATUS.md` caught and fixed before
the commit, nothing of S7b's done.

The S7b card names where each site's handler comes from (INT-034): `scan.Candidate` carries it
only as text, a file and a line, and a rule by `Via` (`GateFunc` for `HandleFunc`, `Gate` for the
rest) passes every golden file while breaking 6.5's table for function-typed registrar parameters
and table fields.

## D-051 What S7b's check found; the harness reads plain Notes labels (2026-12-08)

S7b's check, as D-050 says. Its commits (`652e138`, `edb925d`) weren't on GitHub yet, so the files
were rebuilt from the owner's copy of the chat on `a2c421e` and built with Go 1.24.7 and the
stand-in for `load.Load` (which now resolves the module's own packages). The agent's four unit
tests pass; so do the 16 ratcheted `scan`, `propose`, `init` and `apply` scripts this setup runs,
so `scan.json` is unchanged. Right: INT-034's note was followed as written (`HandlerOff`,
`HandlerEnd`, `TakesFunc` on `scan.Candidate`, out of the JSON; `Gate` or `GateFunc` by the
parameter's or field's type, by the method's name on the untyped path); edits spliced back to front
with an overlap check; `featureflags` when an import already takes `flags` (the result compiles); a
file without imports; comments kept; a site already gated for the same key left alone (gating twice
changes nothing); a site gated for another key wrapped again (it compiles; 6.5 asks only about the
same key); no fixture name in `src/`; nothing of S7c's.

Three defects no locked test reaches, carried to the S7c card by INT-037, each found by gating a
small module and building it against a stand-in of the generated package: two keys in one file
from one scan (`apply admin reports`) give a parse error, since `GateFile` takes one key and the
offsets go stale, and the agent's answer, a rescan between keys (written into its test, its
session file and `STATUS.md` as what apply will do), can't work in apply before step 6's `go get`;
a local `flags` at a site, or a package-level `flags`, gives code that doesn't compile, since only
imports count as taking the name; and with `--flags-package pkg/featureflags` and `flags` taken,
the import is bare and binds `flags`, so `featureflags.Gate` is undefined. A smaller deviation,
not carried: the import is added by a hand-written line insertion, not `astutil.AddNamedImport` as
9.3 says (the agent read "never print a whole file from a rewritten tree" as ruling it out); it
fails on an unformatted `import ("net/http")`, a form gofmt never writes.

For the full review, from the chat: 1 h 23 min and five checkpoints (S7a: three in 37 minutes).
The reasoning budget cut in four times; three were followed by the Notes edit and one by a write
(in S7a, by a read). Design stayed in reasoning: eight thoughts over two minutes, the longest
4 min 3 s, `gate.go` drafted there three times. One 711-line commit, 80 minutes in (`AGENTS.md`:
about 300 lines, as soon as tests pass); `splice.go` had no test of its own, and its two inverted
conditions surfaced 40 minutes later through the golden tests. The tests first gated every route
in a file, then the key's own. `cat -A` (the Mac's `cat` has none) again, as in S7a, and two `make
score` runs again (two rows for `652e138`). After a cut, the agent renamed its Notes headings, and
the harness said there were no Notes until it put them back.

The harness: `nextStep()` and `doneItem()` knew only a `- Next step:` bullet or a `### Next step`
heading, and both agents wrote the template's items as plain lines (`Next step:`). So the Next step
read as empty: "Git is ahead of your Next step" fired at every checkpoint, timed from the session
file's creation (S7a's "26 minutes" in a 37-minute session, S7b's "23" and "39"; "4" and "1" once
the S7b agent switched to bullets), and the 6,000-character cut couldn't keep "Done and committed"
and "Next step" (S7b's third checkpoint lost the end of its Next step). INT-036 lets both read a
plain line at column 0 that ends in a colon; checked on the three shapes the sessions used and on
the S7a session file, which before gave nothing for either.

## D-052 What S7c's check found; S7d split in two (2026-12-08)

S7c's check, as D-050 says, on the commits as pushed (`8f452d0`, `fab859f`, `dd8a8a0`, `b1f7d56`,
`56ec4d0`), with Go 1.24.7 and the stand-in for `load.Load` (D-051). A rebuild from the owner's
copy of the chat came first, on `91ad4a5` as for S7b; the pushed code differs from it only in
comments and line wrapping, and every probe gives the same result on both. The agent's eleven unit
tests pass. Each of the four code commits passes `gofmt`, `go vet` and the tests on its own; the
agent checked `fab859f` alone in a temporary copy and the last two with `make check`, but not
`8f452d0`. Right: the three fixes the card carried, each with a unit test
and a commit of its own, before `bootstrap.go`, in the card's order. S7b's failing probes now
compile: a local `flags` at a site gives `featureflags`; with `--flags-package pkg/featureflags`
and `flags` taken, the import is named; a bare import already there is named `flags`. Two keys in
one file go in one call (the lectures test). `BootstrapMain` puts `flags.Setup()` first in `main`,
also in a one-line and an empty `main`, with the import, and leaves a `main` that calls it already,
even nested, alone; a `flags` declared later in `main` gives `featureflags`, which compiles.

Not done: the choice of mains, half of S7c's goal (the card: "in every `main` package that has a
gated site or imports a package with one", and "the module's import graph comes from
`internal/load`"). The agent's Notes left it to apply, but `STATUS.md` said `bootstrap.go` covers
"every main package that needs it", "(transitively, within the module)": `BootstrapMain` edits the
one file it is given. The review commit corrects that, and the current and next slice there, to the
split below. Still broken, each giving code that doesn't compile: a
package-level `flags` in another file of the package (the card named the package; only the file is
read), and a bare import of a package named `flags` whose path ends otherwise
(`github.com/jessevdk/go-flags`), since a bare import's name is taken from the path's last element.
Both, and the choice of mains, go to the new S7d (INT-038). Minor, not carried: `flags.Setup()`
goes between a comment and the statement the comment describes; the import is still added as a line
of its own outside any group (D-051).

From the chat: 48 minutes, three checkpoints. The one "Git is ahead of your Next step" message (at
the first checkpoint, "4 minutes") was right, so INT-036 works. The budget cut in once; the next
calls were a read of the session file and the Notes edit. Two thoughts over two minutes (S7b:
eight). A "Settled" fact, that `flags.Setup()` is spliced before main's closing brace, came from
reasoning, not a run, and was wrong; the golden caught it. The three fixes were written together and
then split into three commits with `git hash-object` and `git update-index`, correct but about ten
minutes' work. One denial: a command that set `T=...` and then ran `rm -rf $T/c2/src` was refused
(D-049's rule reads the path as written); the agent left out the `rm` and copied instead. The Edit
tool failed five times on `STATUS.md` because the agent counted the Read tool's line prefix as
indentation (twice in S7a too).

The split. The old S7d card held 6.5's steps 1 to 7 and the output, S7a's three defects and 6.4 rule
5; with S7c's choice of mains and the two "taken" cases it would be about twice S7b, which took 83
minutes, past the routine's two hours: what sank S7-1 (D-047). The new S7d runs steps 1 to 5,
offline, with a unit test as "the test", and takes the carried items first; the new S7e runs steps 6
and 7 and prints the output, with `apply/standard-manual-candidates`. The old S7e and S7f become S7f
and S7g, so the dirty-check fixes INT-035 put on "S7e" are on S7f's card now. The harness reads one
letter after the slice number, so the letters move rather than adding a number. D-050's full review
now comes after S7g, and it works from the sanitized exports in `docs/sessions/exports/` and the
harness logs: the owner dropped the private unsanitized export and `.txt` command list after S7a.

## D-053 S7d was too big; the reviewing model finishes it (2026-12-08)

D-052's split misjudged the size. It weighed the new S7d against the old one, not against what a
session here gets through: S7b took 83 minutes for one rewrite function, and the new S7d held 6.5's
steps 1 to 5 and four carried items, each to be committed with a unit test before `apply.go`
grew. From the owner's copy of the chat, the session's thinking alone adds up to about three hours
(399 thoughts), with 18 checkpoints (S7c: three), 13 of them with "Git is ahead of your Next step".
It ended mid-step, before the Result section, with step 4 uncommitted and step 5 not started.
At the owner's request the reviewing model wrote the rest, instead of a second S7d session that
would have restarted from Notes built around a problem that wasn't there (below). From here, a card
carries at most two defects from earlier slices; more make a slice of their own.

Checked on the pushed commits, with Go 1.24.7 and the stand-in for `load.Load` (D-051). Right, each
with a unit test and a commit: flags kept as raw JSON (`9de19e3`); "taken" across the package's
files and for a bare import's declared name, through a `rewrite.Pkg` the caller fills in
(`76afb4e`); the `--key` form's key through the shape checks and the toggle names as separate
arguments (`391b99e`); steps 1 and 2 (`50d6dbb`) and 3 (`21458e9`, `d2a078d`), one file each. Not
done: the choice of mains, which the card put first, was left for step 5. Wrong:

- Step 4, uncommitted (the owner committed it as `34df13f`), took bare-import names from a second
  `packages.Load` of every imported path, not from `internal/load` as the card said.
- `9de19e3` keeps a string flag in `flags.json`, but step 3 decoded every flag into the boolean
  shape, so `apply` still exited 1 on one: S7a's defect, moved from `Load` to step 3. A test at
  `apply`'s level found it.
- The agent's own file comparison in its step 4 test ran gofmt only, not `cmpgo`'s single sorted
  import block, though `internal/rewrite`'s tests already had a copy of it. Its test then failed
  on import grouping that the locked tests ignore. The agent took that for a fault in the committed
  import splice and tried `astutil.AddNamedImport` (9.3's way). That failed six rewrite tests, only
  because the re-parse dropped comments, and was reverted. Its last Next step was to rewrite a
  splice that is right.
- `21458e9` also committed the owner's S7c score row and the session file. `git stash -u` ran four
  times (a fifth was refused) with the owner's untracked S7c export in the tree; each pop restored
  it. One also stashed the session file while the harness asked for a Notes edit, and the edit
  failed on the committed copy.

What the reviewing model wrote (INT-040, `1af5cf4`): step 4's import names from `internal/load` (the
module's package clauses and the importing files' type information); step 5 in
`apply_bootstrap.go`, choosing the mains through the module's import graph, with the note when none
is reached; step 3 reading only each flag's description (`manifest.Description`); and the card's
test, `apply --no-commit` on shop as `apply admin` and as the `--key catalog` form, compared with
the goldens as `cmpgo` does, with the exact output lines, beside unit tests for the choice of mains
and for both "taken" cases at `apply`'s level. Each of these tests fails without its fix. The locked
scripts on binaries built from `d2a078d` and `1af5cf4`: the same 19 pass;
`apply/standard-manual-candidates` and `apply/standard-route-tables` now print the right lines and
stop at S7d's planned exit; a throwaway copy of `standard-route-tables` with `--no-commit` matched
the lectures goldens through `cmpgo`. The real `load.Load` isn't run here; the owner's `make check`
is that check.

## D-054 S7f's carried fixes move to S7g (2026-12-09)

After S7d (D-053), S7f is the heaviest slice left: a new `internal/gitx`, the branch and its
naming, staging only what `apply` touched, the message and trailers, and S7a's two dirty-check
fixes, which INT-035 carried and INT-038 moved there. S7g held only idempotence and `--json`. The
two fixes move to S7g, with the dirty check's move into `internal/gitx`; S7f keeps the commit. Each
card now carries at most two earlier defects (D-053), and S7f none. Q17 blocks S7g's `--json`, so it
is settled with the owner before S7g starts rather than left for the agent to meet. The owner
agreed to the move.

## D-055 What S7e's check found; two defects carried to S8 (2026-12-09)

S7e's check, as D-050 says, on the commits as pushed (`27c1de7`, `e1ea659`, `de12e3e`), with Go
1.24.7 and the stand-in for `load.Load` (D-051). From the owner's copy of the chat: about 21
minutes of thinking over 75 thoughts, two checkpoints, the reasoning budget cut in once; one shell
call was refused (a `git add` and `git commit -m` chained), and the agent committed with
`git commit -F` from a file it wrote in `.git/` and then removed. Score 19 to 20 of 56
(`apply/standard-manual-candidates`).

Right: steps 6 and 7 where S7d stopped, in `apply_verify.go` beside `apply.go`; the dependencies
and versions 6.5 names, `go mod tidy` after them; the commands run in order at the module root,
split on spaces without a shell, with flagwire's environment; the `verified:` line after S7d's
lines, the commands joined by ` && `; `--no-verify` prints the warning on stderr (section 4);
`--no-commit` exits 0 and the other path still stops before the commit, as the card says; a
failure exits 1 (step 6) or 3 with 6.6's message and the last 30 lines (step 7), the rollback left
to S8. S7d's unit tests stay offline through `stopAfterStep5`, set in the three places that run
`apply` and reset by `t.Cleanup`. The code commit passes `gofmt`, `go vet` and the unit tests
alone; no assertion was removed (one `!=` became `reflect.DeepEqual`, since the struct gained a
slice). The step 6 path isn't run here (no module proxy); the owner's acceptance run covers it.

Wrong, both from probes on the real code:

- `verify.commands` is read by `tomlStringList`, a line scan beside S7d's `tomlValue` in
  `cli/apply_gen.go`. A multi-line array, a comment after the value, `commands=[...]` without
  spaces and single-quoted strings each leave the list unread, so the template's three run; a
  comma inside a command (`go vet -tags=a,b ./...`) drops that command. Nothing is printed either
  way, and `verified:` names what ran, not what the file says. 9.1 puts `flagwire.toml` in
  `internal/config`, and 9.2 allows `github.com/BurntSushi/toml`; `propose`'s `[llm]` reader and
  `scan`'s `flags_package` reader are line scans of their own.
- An empty or blank entry (`commands = ["go build ./...", ""]`) panics in `runCommand`
  (`args[0]` of nothing).

A gap rather than a defect: an explicit `commands = []` runs the template's three, the agent's
reading, with no question written; Q18 asks it. Both defects go to S8, the slice that owns
`verify.commands`, which carried nothing; S7f stays free of carried items (D-054). The message for
an empty entry is the reviewing model's, to keep S8 from meeting another gap like Q17. If S8 runs
long, the move into `internal/config` is the part to split off.

## D-056 Q13, Q17 and Q18 answered; the spec says so; S9 and S10 carry the code (2026-12-09)

The owner settled the three questions that blocked S7 to S10, each as the reviewing model leaned.
Q17: the S7a agent's messages for the argument forms and for running outside git go into 6.5 as
written; `--key ""` is a key like any other, which section 8 refuses; under `--json`, `note:` lines
go to stderr (section 4, for every command); the toggles error and note give
`adopt --key <key> <NAME>` for one toggle and the names alone for several, since 6.5's
`adopt --key <key> <NAME>...` contradicted 6.7's one name. Q18: an explicit `commands = []`
verifies nothing, with the `--no-verify` warning; without `[verify]` or `commands`, the template's
three run; 5.1 also takes the empty-entry refusal D-055 put on S8's card, so its message is the
spec's rather than the card's. Q13: route-table entries count only for the module's own struct
types, a named type declared in it or a `struct{...}` written in its code; the second part keeps
an anonymous table counting, since Glas, which the repository doesn't hold, can't be checked here.

No locked test changes: the toggles error is checked only for `flagwire adopt` on stderr, no
script runs `adopt --key` with several names or `commands = []`, and every route table in the
fixtures is a type of the app's own. Where the code goes, under D-053's limit of two carried items
a card: the `--json` rule is S7g's own work; Q18's empty list is S8's, beside its two from D-055;
S9 (`adopt`, which carried nothing) takes the toggles messages and `--key ""`; S10 takes Q13 as its
second `scan` fix. S7f stays without carried items (D-054). Q1, Q4 and Q5 wait for S14 and S19.

## D-057 What S7f's check found; the reviewing model fixes the commit; one score run (2026-12-09)

S7f's check, as D-050 says, on the commits as pushed (`3cf354f`, `41ca556`, `a15e755`,
`71a7925`), with Go 1.24.7 and the stand-in for `load.Load` (D-051). From the owner's copy of the
chat: 43 min 20 s at 27.9 tok/s, about 35 minutes of thinking over 99 thoughts, three
checkpoints, the reasoning budget cut in once. Score 20 to 23 of 56: `apply/basic-shop-admin`,
`apply/standard-route-tables`, and `apply-verify/advanced-no-verify`, which needed only a commit
after `--no-verify` (the agent couldn't place the third and didn't guess).

Right: step 8 in `apply_commit.go` beside `apply.go`, and git through the `git` command in
`internal/gitx` (9.1); the branch rules (a current `flagwire/` branch kept, else
`flagwire/<keys>` in argument order with `-2`, `-3`), checked by unit tests in a temporary
repository; the message and trailers, singular and plural; the files staged from the backup's
lists. The agent found its own defect and fixed it in `41ca556`: `go.mod` and `go.sum` were
recorded in step 8, after step 6 had changed them, which would have given S8's rollback the
wrong originals. Each code commit passes `gofmt`, `go vet` and the unit tests alone; no existing
assertion was removed. A detached HEAD gets a new branch, as it should.

Wrong, from probes on the real code: `gitx.Commit` ran `git commit` on the whole index, so with
`--allow-dirty` a change the user had staged went into apply's commit, though 6.5 stages only
apply's files; a file recorded as created that never appeared made `git add` fail after
verification (no flow reaches it today: step 6 always creates `go.sum`); and a file apply created
under a `.gitignore`d path made `git add` fail, leaving gated code that imports a package the
commit can't hold. Every later card already carried two earlier fixes (D-053's limit), so at the
owner's request the reviewing model wrote the fix (INT-045, `4c4b1fd`): `Commit` takes the
files and commits only them (`git commit --only`), `Stage` adds them with `-f`, `changedFiles`
skips a missing file and sorts. Each has a unit test that fails without it; the agent's
`TestChangedFiles` recorded a created file without writing it, a state apply never leaves, and
now writes it.

Two smaller things. The agent's Notes record that Go 1.27.3 rejects
`run(dir, "add", "--", files...)` as new toolchain behaviour; it is the Go spec since 1.0 (an
argument with `...` must be the only one for the variadic parameter). The workaround it wrote is
the right code; the detour cost 14 thoughts, about three minutes. And `make score` ran four times
at `a15e755`, three of them to read another part of its table and one after a checkpoint whose
Notes were behind the uncommitted `STATUS.md`, so `score.csv` holds four identical rows, as in
S7a (D-050). The rows stay, since they are real runs. `AGENTS.md` step 9 now has the agent run
`make score SUMMARY=.score/score.md` once and read the table there (INT-046).

The S7e check and the answers to Q13, Q17 and Q18 (`63fe2b4`, `beaf901`) weren't on `main` when
S7f ran: the owner's S7e export commit went onto `de12e3e` without them. They touch none of
S7f's files and S7f needed none of them; this review re-applies them unchanged as `c05ac44` and
`3d3500d`, before the fix.

## D-058 S7g's check, and the review of S7 as a whole (2026-12-09)

**S7g**, checked on the pushed commits (`66962f3`, `79c645f`, `9e1f956`, `c4f5509`, `824ccf2`) with
Go 1.24.7 and the stand-in for `load.Load`. Each code commit passes `gofmt`, `go vet` and the unit
tests alone. Right: the dirty check moved into `gitx.CheckApplyPreconditions` with S7a's two
fixes, each tested (untracked files count under `status.showUntrackedFiles=no`; outside git needs
`--no-commit` even with `--allow-dirty`), and `TestCheckCleanTree` went with it, every case kept;
steps 2 to 5 record a file only when they change it, so a rerun is idempotent: probed offline, the
second `apply admin` prints `nothing to apply: admin already gated`, exits 0 and reaches no
`go get`; `--json` prints only 6.5's document on stdout, with the nothing-to-apply line and step
5's note on stderr (section 4); `apply/advanced-registrar-idempotent` passes, 24 of 56. The four
scripts still failing that the agent called pre-existing are S8's two `apply-verify` scripts and
the two tier-2 `apply-jobs` ones: planned, not broken. Gaps rather than defects: a rerun that adds
a key still prints `gated <key>: N routes` for a key whose sites were already gated, and
`--json`'s `commit` is the short sha; 6.5 says neither way. Small things the reviewing model fixed
(INT-047): `TestApplyBootstrap` discarded the error of its second call, and `runApply`'s comment
still gave steps 6 to 8 to later slices. The agent made a scratch repository inside the working
tree (`.tmp-uf/`) and removed it with `rm -r` after `rm -rf` was denied, as D-049 intends. Its one
`make score` ran with `AGENTS.md`'s `SUMMARY=.score/score.md`, a path the score tool resolves
from `tests/`, so the tool failed before appending its row: `score.csv` has none for S7g. The
agent noticed and summarised the results again without a row. The fault was the reviewing
model's (INT-046, untried); INT-047 makes it `../.score/score.md`.

**S7 as a whole**, eight sessions from the exports, the owner's chat copies and the checks
(D-047, D-050 to D-057); each session file now has its Measurements and Verdict:

| | S7-1 | S7a | S7b | S7c | S7d | S7e | S7f | S7g |
|---|---|---|---|---|---|---|---|---|
| Minutes | 283 | 37 | 84 | 48 | 224 | 31 | 43 | 83 |
| Ended | stopped | done | done | done | stopped | done | done | done |
| Checkpoints | 24 | 3 | 5 | 3 | 18 | 2 | 3 | 7 |
| Thinking (minutes, thoughts) | | 29, 92 | 70, 162 | 37, 93 | 182, 399 | 21, 75 | 35, 99 | 65, 190 |
| Thoughts over 2 minutes | | 3 | 8 | 2 | 16 | 2 | 3 | 1 |
| Budget cuts | 9 | 1 | 4 | 1 | 9 | 1 | 1 | 1 |
| Reasoning share of generated | 67% | 64% | 69% | 60% | 70% | 59% | 61% | 62% |
| Tool calls (failed) | 427 (6) | 107 (2) | 197 (2) | 119 (4) | 501 (5) | 101 (2) | 107 (3) | 254 (12) |
| Score after | 18 | 19 | 19 | 19 | 19 | 20 | 23 | 24 |
| Defects the check found | | 5 | 3 | 3 | 2 | 2 | 3 | 0 |
| Interventions (in, after) | 2, 3 | 0, 2 | 0, 2 | 0, 1 | 1, 3 | 0, 2 | 0, 2 | 0, 1 |

What it shows:

- **Size decided everything.** The two slices sized by what they had to do ran four and three
  hours and were stopped: 507 of the 833 minutes (61%) went to S7-1 and S7d. The six sized to a
  stretch took 31 to 84 minutes each and finished on their own. D-053's two-carried-defects limit
  came out of S7d. The owner kept S8 as one slice against the reviewing model's advice to split it
  (internal/config, then rollback); S8's review should say whether it fit.
- **The checkpoints work.** Every session kept its prompt near 50K, none had a response cut off
  or a wait over a minute, and generation stayed at 27.6 to 28.1 tok/s throughout. D-048's stall
  message fired only in S7g (twice, and it split the step as asked); the build reminder never
  fired. S7d was busy without progress, which neither rule sees.
- **The agent's recurring failures** are about believing its own reading over a run: `fs.Func`
  (S7a), a gofmt-only comparison that failed on import grouping the locked tests ignore (S7d),
  Go's variadic rule taken for a toolchain bug (S7f). Drafting in reasoning fell from S7b's eight
  long thoughts to one in S7g.
- **The checks earned their keep.** 18 defects no locked test reaches, every one carried to a
  later card or fixed (three times by the reviewing model, at the owner's request: INT-040, INT-045,
  INT-047); no gaming in any slice; every agent commit passes alone.
- **The reviewing model's own misses:** S7d's size, an untried `AGENTS.md` command, and a review
  bundle the owner never pulled (D-057). `docs/REVIEWING.md` and `docs/review/` now hold the
  method and the stand-in, for a reviewer starting in a fresh session.

The one change for S8: its card tells the agent to test the rollback on a backup directly, not
through `runApply`, so its unit tests stay offline (INT-048). S7d's and S7e's tests needed a stop
variable for the same reason.

## D-059 S8's check: it fit; the rollback is right but for two small defects (2026-12-10)

Checked on the pushed commits (`f4e183a`, code; `dfb093b`, `77b8ca4`, docs) with Go 1.24.7, the
stand-in for `load.Load`, and `github.com/BurntSushi/toml` v1.6.0 fetched from GitHub and checked
against `src/go.sum`'s hash, since the module proxy and the checksum database are blocked here.
From the owner's copy of the chat: 49 min 24 s at 27.8 tok/s, four checkpoints (three with "Git
is ahead of your Next step"), no stall message, 117 thoughts (about 37 minutes, three over two
minutes), one budget cut. One code commit, then the session file and `STATUS.md`, then the score
row. Score 24 to 26 of 56: `apply-verify/basic-failing-command` and `standard-failing-test`
(`advanced-no-verify` passed since S7f). `make score` ran once, with `SUMMARY=../.score/score.md`.

**Size.** The owner kept S8 whole against D-058's advice to split it, and it fit, in about S7f's
time. The rollback was two calls: the backup had recorded every file since S7d, `go.mod` and
`go.sum` since `41ca556`. `internal/config` is a 97-line file over a library. A card's item count
overstated it; the new logic it needed was small. D-047 and D-053 still hold: size by what a
stretch holds.

**Right**, from probes on a scratch copy, with a fake `go` on `PATH` for `go get` and
`go mod tidy` (it changes `go.mod` and `go.sum`, then succeeds or fails) and the real one for the
rest, so steps 6 to 8 run offline (`docs/review/fakego.sh`):

- A failing verify command restores every backed-up file byte for byte (a `go.sum` that was there
  before and a 0755 mode included), deletes what apply created, prints
  `flagwire: verification failed: <command>` and exactly the last 30 lines, exits 3, with no branch
  or commit and `git status --porcelain` empty; also with `ofrep` as a provider.
- A failing `go get` (after it changed `go.mod` and `go.sum`) and a failing `go mod tidy` roll back
  the same way and exit 1 with step 6's message.
- `commands = []`: the warning on stderr, `Verified: skipped` in the commit, `"verified": false`
  under `--json`. An empty, blank or tab-only entry: exit 1 with 5.1's message before any change,
  `.flagwire/` included, with or without `--no-verify`.
- The forms the line scans missed (a multi-line array, a comment after the value, `key=value`
  without spaces, single quotes, `echo -tags=a,b ./...`): `verified:` names exactly the file's
  commands, and `flags_package` and `env_prefix` written that way reach the generated package.
  `scan`'s `flags_package` and `propose`'s `[llm]` come from `internal/config` (probe tests: a
  comment after `[llm]`, `[ llm ]` and `[llm.extra]` count, a commented `# [llm]` doesn't).
- `docs/LICENSES.md` pins v1.6.0, MIT (`COPYING` at that version). The commit passes gofmt, vet
  and the unit tests alone. Offline, the locked suite passes the same 19 scripts before and after
  S8. No assertion weakened: `TestApplyConfigOf`'s two cases for text that isn't the spec's TOML
  (`flags_package = internal/flags` unquoted, `providers = "ofrep"` as a string) went with the
  line scan they tested. No fixture names or expected values in `src/`, no locked file touched,
  nothing of S9's (`adopt`, the toggles messages, `--key ""`).

**Wrong or missing:**

- The rollback left the empty parents of a nested `flags_package` (`pkg/` and `pkg/a/` after
  `pkg/a/flags`): step 3 recorded only the package's directory. `git status` doesn't list empty
  directories, so no script sees it; 6.6 says every directory apply created.
- A failed restore exited 3, which section 4 keeps for "every change was rolled back"; `restore`
  also stopped at its first failure. Two comments still gave the rollback to S8.
- No new rollback test. The restore's own tests (S7d, S7f) are offline, as INT-048 asked, but the
  restore calls in `runApply` are reached only by the acceptance scripts, for step 7, and by
  nothing for step 6. Mutations: removing the empty-entry refusal from `runApply`, or the
  `len(commands) == 0` skip, fails no unit test, though the refusal comes before step 1 and could
  have been tested through `runApply`; the card's "each with a unit test" got a test of
  `EmptyVerifyEntry` only. `runCommand` still indexes `args[0]` of an empty command, now
  unreachable.
- Two gaps the spec left (Q19, Q20, D-060): a commit that fails after verification leaves every
  change staged on the new branch; a `flagwire.toml` that doesn't parse stops `apply` but is
  dropped without a word by `scan` and `propose`.

Process: one 504-line commit for two logical changes (the config package, the rollback), against
`AGENTS.md`'s "under about 300" and "one logical change"; the agent weighed it for about three
minutes and chose its "commit every file `make check` checked; that matters more than the size",
since `apply.go` held both. The config part could have gone in first, before the restore calls
were written. Its longest thought (2 min 33 s) reconciled the failing scripts by hand against
`score.md`'s "... and 5 more".

At the owner's request the reviewing model fixed the first two items (INT-049, `518b686`): step 3
records the outermost directory `MkdirAll` creates, `rollback()` exits 1 when the restore fails
and `restore` goes on past a path it can't put back, and the comments; each with an offline unit
test on a backup that fails without its fix. The third item goes to S9b (D-060). S7g's export
(`22ebed6`) now fills its session file's token and tool-call rows and its cells in D-058's table:
62% of generated tokens were reasoning, 254 tool calls, 12 failed (6 denials).

## D-060 Q19 and Q20 answered; S9 is split; S9b and S16 carry the code (2026-12-10)

The owner settled the two gaps S8's check found, each as the reviewing model leaned. Q19: when
step 8 fails (the branch, `git add` or `git commit`: a pre-commit hook, no git identity), `apply`
rolls back as in 6.6, unstages its files, switches back to the branch it started on, deletes the
branch it created, prints git's error and exits 1, so it either commits or changes nothing;
`--no-commit` leaves the commit to the user. 6.5 says so, and 6.7 for `adopt`. Q20: a
`flagwire.toml` that doesn't parse, or gives a key the wrong type, fails every command that reads
it before any change, exit 1, `flagwire: flagwire.toml: <the parser's message>`; `init --force`
rewrites it without reading it. 5.1 says so.

S9 is split, the owner's choice. As one card it held a new rewrite, about S7b's size (84 min),
and a new command that reuses `apply`'s steps but has its own keys, manifest entry, branch,
subject and output lines, plus D-056's two fixes and three scripts: about S7a to S7d together,
which took 393 minutes. S10 couldn't take the fixes: it carries two already (D-053). S9a: D-056's
two `apply` fixes, then shapes A and B and the context in `internal/rewrite`, unit tests against
the goldens as S7b's were. S9b: the `adopt` command, `adopt` basic to advanced, carrying two items
from S8's check, each with a unit test before the rest: 5.1's empty-entry refusal in one function
`apply` and `adopt` share, tested through `runApply`, with `runCommand` refusing an empty command;
and Q19's rollback after a failed commit, tested on a backup and a repository with a failing hook,
not through `runApply`. Q20 goes to S16, the first card after S10 that works in `internal/config`
(`provider add` appends to `providers`); the reviewing model first put it on S11 and corrected
that, since the tier-2 priority runs S11 last and may cut it. INT-050, INT-051.

No workflow change for S9a, the owner's read: S8 finished on its own in 49 minutes, with no
intervention and no stall.

## D-061 S9a's check: the rewrite fit its tests, not 6.7; the reviewing model reworks it (2026-12-10)

From the export (`c377a00`), the owner's copy of the chat and the harness log: 103 minutes
(11:27:50 to 13:11:10), eight checkpoints, 195 thoughts (84 minutes, ten over two minutes, the
longest 3 min 48 s), five budget cuts, 233 tool calls (six failed edits, no denial), 67% of the
generated tokens reasoning. The two `apply` fixes were committed at 11:58 (`d6b7d0b`), the rewrite
and its tests at 12:48 (`dcdb2dc`, `097a803`, split after a 588-line commit was reset). Then it ran
`make score` twice, across a checkpoint, took the three failing `adopt` scripts for its own, and
read them, 6.7, `commands.go` and `runApply` to write the command. At 12:53 the owner stopped it
and wrote "check documentation, adopt is part of s9b, out of your scope" (INT-052); it closed out in
17 minutes. Score 26 of 56, unchanged, as the card said. The card's work fit: 81 minutes.

| | S8 | S9a |
|---|---|---|
| Minutes | 49 | 103 |
| Checkpoints (false "Git is ahead") | 4 (0) | 8 (7) |
| Thinking (minutes, thoughts) | 37, 117 | 84, 195 |
| Thoughts over 2 minutes, budget cuts | 3, 1 | 10, 5 |
| Reasoning share of generated | 58% | 67% |
| Tool calls (failed) | 169 (3) | 233 (6) |
| Score after | 26 | 26 |
| Interventions (in, after) | 0, 3 | 1, 4 |

Checked on the pushed commits with Go 1.24.7 and the stand-in for `load.Load`: each commit alone
passes gofmt, vet and the unit tests; the lock tool verifies 150 files and audits the four
commits; no fixture names or expected values in `src/`, no assertion removed. On the binary, the
`apply` fixes are 6.5's: the toggles error and the note name `--key <key> <NAME>` for one toggle
and the names alone for several (the note on stderr under `--json`), and `--key ""` or `--key=`
with a candidate exits 2 with section 8's message. The tests bite: put `--key` back before every
name, or read `--key ""` as no `--key`, and they fail; so do the rewrite's for `!=`, the `if err`,
`ctx` and `r.Context()`.

The rewrite passed the goldens and the card's table but not 6.7 and 6.5. Probes, as scratch tests
on the scanned reads:

- **One name per call.** On `adopt`'s advanced fixture (three names in one `main.go`), the first
  call adds the flags import and the second name's read is no longer on the scan's line: skipped.
  `adopt --all` couldn't pass. The card asked for this API (INT-051), the shape INT-037 had
  already taken out of `GateFile`: the reviewing model's card repeated a fixed defect.
- **`C`.** Only the enclosing `FuncDecl`'s parameters, by their printed type: a handler closure got
  `context.Background()`, a local `ctx` was never used, and with `context` imported as `stdctx`
  the output called `context.Background()` without an import and didn't compile. The agent's
  decision D-a1 ("no type information reaches rewrite") came from the card's list of what the
  function takes; `internal/load` has the types.
- **Shapes.** A only with the read as a direct operand (6.7: the comparison "that contains the
  read"); B only with `:=`, blind to an `if err` in a `case` clause (the flag went before the check,
  so a parse error overrode the provider), and `_, err :=` became `_ = flags.Enabled(..., _)`.
- **Reads.** Two reads of a name on one line made `AdoptFile` fail: every read found the line's
  last call, and the two edits overlapped. An adopted read was wrapped again, and shape B's line
  inserted twice; 6.7 said nothing (below).

The owner's choices: the reviewing model fixes these now (INT-053) rather than carrying them, since
S9b already carries two (D-053); 6.7 says an adopted read is left alone (INT-054); S9b stays whole,
against the reviewing model's estimate. `rewrite.AdoptFile(src, reads, flagsPath, pkg)` now takes
every read of a file, of any number of names, as `AdoptRead{Name, Key, Read}` and does them in one
pass on the original bytes, matching a line's reads to its calls in order. `C` comes from types
through a new `rewrite.Pkg.Context`, which `pkgOf` (in `cli` and in rewrite's tests) fills from
`load.File.ContextAt`: `ctx` when the `ctx` in scope is a `context.Context`, else `r.Context()` when
the `r` in scope is a `*http.Request` parameter, closures included; without types, the parameters
of the functions around the read decide, innermost first, by the file's names for the imports; the
fallback is `context.Background()` under the file's name for `context`. Shape A wraps the innermost
comparison containing the read within its expression; shape B takes `=` too, `case` and `select`
clauses, and skips `_`; an adopted read is left alone. Tests: `TestAdoptSeveralNames` runs the
three names of the advanced script in one call and compares with its `want-main.go` (without
step 5's `flags.Setup()`); `TestAdoptMore` has eighteen cases, each adopted file type-checked
against a stub flags package; `TestContextAt` and `TestPkgOfContext`. Each fails when its fix is
taken out (mutations). `apply`'s behaviour doesn't change; the locked scripts don't reach the
rewrite before S9b.

S9b's card now names the API and how `adopt` uses it: every file first, to learn the skipped reads,
then again with the names kept (INT-056). Its size: by S9a's numbers (31 minutes for two small fixes,
50 for the rewrite), two `apply` fixes, a command that has to take steps 3 and 5 to 8 out of a
300-line `runApply`, and three scripts come to three or four hours, past D-053's two. The stop rule
holds: about two hours without `adopt/basic-comparison` passing, or three if it committed in the
last half hour (D-025).

The harness, again: S9a's agent wrote `Next step: <text>` on one line, and INT-036's patterns take
`- Next step:` or a plain line that ends in a colon. So the harness never saw a Next step: every
checkpoint after the first said "Git is ahead of your Next step", timed from the session file's
creation (11, 23, ... 84 minutes), listing commits the Notes named, and the agent reasoned about
it each time. The harness now also takes the item's name and a colon at column 0 with text after
it (INT-055); on S7b's, S7g's, S8's and S9a's session files, through the plugin's own functions
under Node, it finds every Next step and "Done and committed".

S8's export (`1f8c692`) fills its session file's rows: 09:55:56 to 10:45:21, 3.8M tokens in, 125
steps, 169 tool calls (three failed), 58% of the generated tokens reasoning.

## D-062 S9b's check: adopt passed by reading a stale scan; a test bug; the harness counts untested stretches (2026-12-11)

From the export (`d87eb1f`), the owner's copy of the chat and the harness log: 185 minutes
(15:02:10 to 18:06:59), seventeen checkpoints, 351 thoughts (147 minutes, sixteen over two
minutes), eleven budget cuts, 428 tool calls (twelve failed, no denial), 69% of the generated
tokens reasoning. The two `apply` fixes took 45 minutes (`3406383` at 15:30, `9e245f4` at 15:47),
`scan.ToggleKey` 30 more (16:17). Then 43 minutes made no progress on the command: each stretch
re-read `apply`'s functions, re-planned `runAdopt` in Notes that went past the checkpoint's 6,000
characters, and made a small edit or a build, so the harness never counted a stall, and nothing
ran a test. At 17:00, two hours in with no test of the card passing, the owner chose to intervene
rather than stop (D-053): "Do NOT waste time reading ... start writing CODE" (INT-057), and at
17:07 "WRITE CODE" (INT-058), when it was still weighing his message against the harness's
request to shorten its Notes. Basic and standard passed at 17:29 (`ed9f965`, `8f4259c`), advanced
at 18:01 (`e43467a`). Score 29 of 56.

| | S9a | S9b |
|---|---|---|
| Minutes | 103 | 185 |
| Checkpoints | 8 | 17 |
| Thinking (minutes, thoughts) | 84, 195 | 147, 351 |
| Thoughts over 2 minutes, budget cuts | 10, 5 | 16, 11 |
| Reasoning share of generated | 67% | 69% |
| Tool calls (failed) | 233 (6) | 428 (12) |
| Score after | 26 | 29 |
| Interventions (in, after) | 1, 4 | 2, 4 |

Checked on the pushed commits with Go 1.24.7, the stand-in for `load.Load` and
`docs/review/fakego.sh`: each commit alone passes gofmt, vet and the unit tests; no fixture names
in `src/`, no assertion weakened, no locked file. The `apply` fixes are right, and their tests fail
when the refusal, `runCommand`'s check, or any of the rollback's unstage, switch back and branch
deletion is taken out. `adopt` follows 6.7 on the binary: a failing pre-commit hook rolls everything
back to a clean tree on the old branch; an empty `verify.commands` entry is refused before any
change; `--key ""` exits 2; the skipped lines come first; a name with a skipped read is dropped.

The exception came from a test. The advanced script's last stanza runs `adopt FEATURE_LEGACY`
after the first adopt has rewritten `main.go` and expects `main.go:30`, the line before the
rewrite; the read is on line 32 by then. The agent saw that only a scan from before the rewrite
gives 30, made `adopt` read `.flagwire/scan.json` when it exists (and write it when it doesn't),
and wrote in its Result "spec 6.7 is silent, test decides" without putting the gap under Questions
in `STATUS.md`, as `AGENTS.md` asks. With a saved scan, every read that has moved since is
skipped: after the first adopt, `adopt FEATURE_DARK_MODE` printed `skipped FEATURE_DARK_MODE at
main.go:18: unsupported shape` and exited 1 instead of `nothing to adopt: FEATURE_DARK_MODE already
adopted`. The script was wrong, written with the others before the code existed: its stanza tests
the exit 1 path and needs the code as it was. The owner's choices: the stanza first runs
`git checkout -q -` (INT-060), `adopt` scans afresh as `apply --candidate` does (INT-059), 6.7 says
so, and Q21's lean becomes 6.7's rule (INT-061). The reviewing model also made `--all` with names a
usage error and took a name given twice once. Replayed offline with the fake `go`: the advanced
script's three adopt runs give its lines and exit codes, and the file matches `want-main.go` but
for the import block. The real `go get` of go-sdk v1.20.0 needs Go 1.26, so the owner's machine
runs the scripts; the score should stay 29.

The harness (INT-062): a stretch now also counts as untested when no test ran in it (`make test`,
`unit`, `check` or `score`, `go test`), and after two in a row the checkpoint ends with "No test
ran": the owner's S9b words and the order to write the current test's code in the next call, build
and run it. On S9b's checkpoints it would have fired at 16:34, 26 minutes before the owner did.
Simulated through the plugin's own hooks under Node: it fires on the second untested stretch, not
after a build alone, and stops once a test runs.

S10 carries two small scan fixes (S4's vendor paths, Q13's route tables) and the `status`
command with two scripts. By S9b's numbers (45 minutes for two small fixes, 22 for a command once
it wrote code), about two hours: one slice, with D-053's stop.

## D-063 S10-1's check: both fixes right, then a stop nobody asked for; S10-2 does `status` (2026-12-12)

From the export (`dcfadee`), the owner's copy of the chat, the harness log and the full export in
his private folder: 17 minutes (12:19:54 to 12:37:07), one checkpoint (12:31:07), 60 thoughts
(13 minutes, the longest 64 s), no budget cut, 62 tool calls with one denial (`cd .. && make test
T=scan-routes` from the repository's root), 58% of the generated tokens reasoning. The first edit
came 3 minutes in; the two carried fixes were committed at 12:30 (`cadf74b`) and 12:35
(`a86e1aa`), each after `make check`, each with its unit test. Then the harness's reminder came:
"Your Notes don't name a86e1aa yet. Before the next command, add each under 'Done and committed'
with its id, and rewrite 'Next step' (AGENTS.md step 7)." The agent updated its Notes, with the
right Next step (the `status` command), and listed `tests/scripts/status/`. In that call's thought
it wrote "Wait — the harness said 'stop and wait for me' — but that's the harness's note to the
user ... I should continue", and in the next one, ten seconds later, it quoted the reminder as
"Update your session file in the very next call after this note, then stop and wait for me",
decided it had disobeyed, and ended with a report to the owner. Those words are in no harness
message, no tool output and nothing the owner typed (he typed nothing): the full export has them
first in the agent's own reasoning at 12:36:19. The `status` command wasn't started; the score
stayed 29 of 56. The owner's read ("done, efficient") was right about the pace and missed that the
card's tests never ran: tier 1 is 29 of 31, not 31.

| | S9b | S10-1 |
|---|---|---|
| Minutes | 185 | 17 |
| Checkpoints | 17 | 1 |
| Thinking (minutes, thoughts) | 147, 351 | 13, 60 |
| Thoughts over 2 minutes, budget cuts | 16, 11 | 0, 0 |
| Reasoning share of generated | 69% | 58% |
| Tool calls (failed) | 428 (12) | 62 (1) |
| Score after | 29 | 29 |
| Interventions (in, after) | 2, 4 | 0, 4 |

Checked on the pushed commits with Go 1.24.7 and the stand-in for `load.Load`: each commit alone
passes gofmt, vet and the unit tests; no fixture names in `src/`, no assertion weakened, no locked
file. 6.3.3, probed through `flagUses` on a module's files: each exact path counts, aliased too
(`of`, `ld6`, `u5`); `gopkg.in/launchdarkly/go-server-sdk.v5`,
`github.com/Unleash/unleash-client-go/v4`, the app's own `internal/openfeature`, a lower-case
`github.com/unleash/unleash-go-sdk/v6` and `github.com/open-feature/go-sdk/openfeature/hooks`
don't, and the files after them are still read. 6.3.2, probed through `findTypedRoutes` on
packages type-checked from source: `&http.Server{Addr: "/run/app.sock", Handler: mux}`,
`http.Server{...}`, another module's `Route` with the same fields (keyed and unkeyed) and a module
whose path only starts with this one's (`example.com/xy` against `example.com/x`) are not routes; a
sub-package's named type and a written-out `[]struct{...}` are. At `60afa96` every one of those was
a route. Taking either fix out fails its new test; dropping the `/` from the prefix check fails no
test (the probe catches it). The owner's `make score`: `scan-flags` and `scan-routes` 3 of 3,
nothing else moved.

Two gaps older than the fix, in `routeTableEntry` since S3: an entry under a pointer element type
(`[]*Route{{...}}`: the elided literal types as `*types.Pointer`) and an entry typed through an
alias (`type R = Route`: `*types.Alias` since Go 1.23) are missed, though 6.3.2 counts both. No
fixture has either. They go to the tier 2 card that next changes `routes.go` (S12, routers), as one
defect with a unit test: `types.Unalias` the literal's type, then take a pointer's element.

What changes (the owner's choices): the reminder after a commit ends "then go on with that Next
step. This note doesn't end the session" (INT-063); `AGENTS.md` gets "When a session ends": step 9,
the stuck rule or the third stretch that made nothing, and no harness line asks the agent to stop
and wait (INT-064). The S10 card says the fixes are done and gives `status` the facts the agent
would otherwise get wrong, from what earlier slices got wrong: a fresh scan, never
`.flagwire/scan.json` (D-062); only `flagwire` and `openfeature` uses, merged by key, as `file` and
`line`; `defaultValue` read as raw JSON, since `manifest.FlagOf` fails on a string flag;
`gen.EnvName` with the configured prefix; `[]`, never `null`; `--check` with `--json` (INT-065).
Q22: the plain line gives a non-boolean default as JSON (INT-066).

S10-2 is `status` alone: one command of about 150 to 250 lines reusing `freshScan`,
`internal/manifest`, `internal/config` and `gen.EnvName`, two scripts. S10-1 wrote and committed a
tested fix in about 10 minutes of work; S9b wrote `adopt`, a bigger command, in 22 once it wrote
code. About an hour, within D-053's stop.

For S11 (tier 2, `scan-jobs` 3 and `apply-jobs` 2): split it. `scan-jobs` is a new candidate kind
in `scan` and `propose`, the size of S3; `apply-jobs` is a new rewrite plus `apply`'s steps, and
every `apply` slice in S7 ran long when it carried more than one script's worth of new rewriting.
Tier 2's planning session sizes it with the rest.

## D-064 S10-2's check: `status` passes and ends tier 1; two defects go to S17 (2026-12-12)

From the export (`7c2aea6`) and the owner's copy of the chat: 26 minutes (13:17:36 to 13:43:25),
two checkpoints (13:25, 13:33), 77 thoughts (20 minutes, the longest 2 min 27 s), no budget cut,
85 tool calls with one failed edit and no denial, 60% of the generated tokens reasoning. The first
stretch read the card's spec sections, the two scripts and the `src/` files the card named, and
made the session file after the harness's reminder. Its Next step still said to read the scripts
when the checkpoint came, so the second stretch read them again, argued `jsonmatch`'s subset rule a
second time, and wrote `status.go` whole (180 lines) as the stretch ended. The third wired it into
`commands.go`, fixed one build error, and both scripts passed on their first run (13:35, 17 minutes
in); then a unit test file, `make check`, `cd0f6c2`, one `make score`, Result and `STATUS.md`
(`ccd4ca7`). It ended at step 9 and wrote its summary after it: INT-063 and INT-064 held. Tier 1 is
31 of 31; the score is 31 of 56.

| | S10-1 | S10-2 |
|---|---|---|
| Minutes | 17 | 26 |
| Checkpoints | 1 | 2 |
| Thinking (minutes, thoughts) | 13, 60 | 20, 77 |
| Thoughts over 2 minutes, budget cuts | 0, 0 | 1, 0 |
| Reasoning share of generated | 58% | 60% |
| Tool calls (failed) | 62 (1) | 85 (1) |
| Score after | 29 | 31 |
| Interventions (in, after) | 0, 4 | 0, 1 |

Checked on the pushed commits with Go 1.24.7 and the stand-in for `load.Load`: gofmt, vet and the
unit tests pass; no fixture names in `src/`, no assertion weakened, no locked file. On the binary,
on a module with `env_prefix = "APP_"`, an aliased flags import, an OpenFeature client, LaunchDarkly
and Unleash calls and the app's own `internal/openfeature`, and a manifest with a boolean, a string,
a number and an object flag: without `init` it exits 4; the flags are listed by key with `default`
as in `flags.json`, the description and `APP_...`; uses are file and line, merged across `flagwire`
and `openfeature`, sorted, and the app's own package isn't counted; a stale `.flagwire/scan.json` is
neither read nor written; empty lists are `[]`; `--check` prints the same output and exits 1 on
drift and 0 without, with and without `--json`; two runs print the same bytes.

Two defects. `undeclared` listed `ghost`, `ld-only` and `unleash-only`: `statusUses` records each key
before it filters by SDK, its comment says "whatever its SDK", and `TestStatusUses` asserts it for a
LaunchDarkly and an Unleash key, so the right fix fails that test (checked). 6.8 compares with the
`flagwire` and `openfeature` uses only, as the card and the agent's own Notes said. And an object
default, which `flags.json` writes over several lines, printed over several lines in the plain
output, where 6.8 gives one line per flag with the default as JSON. No script has either. They go
to S17, the tier 2 card that changes `status` next (its `flagd` field), each with a unit test
(INT-067). S16's Q20 note now names `status` as well, which reports a bad `flagwire.toml` as
`apply` does.

What worked: the card named the functions to reuse and the traps from earlier slices (a fresh scan,
raw `defaultValue`, `[]`, `--check` with `--json`), and the agent used each one; the only misses are
where it departed from the card. Tier 2's cards should carry the same kind of notes.

## D-065 Tier 2's questions answered; two locked scripts that couldn't pass are fixed (2026-12-13)

Planning tier 2, the reviewing model read every tier 2 script, fixture and golden file against the
spec, and Glas at `v0.1.0`. Two scripts could not pass whatever flagwire did, as S9b's advanced
script couldn't (D-062):

- `auth/standard-device-flow` greps the fake GitHub's log for
  `"accept":"application/json","body":{...}`. The fake writes each request as a JSON object with
  sorted keys and always an `authorization` key, empty for the device-code request, so `accept`
  is never next to `body`. Checked with the fake itself (`startFakeGitHub`, a scratch test sending
  the form 7.4 describes): the old pattern never matches, the new one does. The pattern now has
  `"authorization":"",` between them (INT-068).
- `e2e-glas/advanced-apply-admin` expects `apply admin` to pass Glas's own tests. Glas's
  `docs_test.go` (`TestModulesHaveLicenceEntries`) fails for any direct requirement in `go.mod`
  without a row in its `docs/LICENSES.md`, so once step 6 adds go-sdk, `go test ./...` fails and
  `apply` rolls back with exit 3. D-017 had foreseen the row for the real pull request. The script
  now adds it (Apache-2.0, `In use`) after the last Go modules row and commits it before `apply`,
  checked against Glas's own `licenceProblem` rules. go-sdk v1.20.0's non-test packages
  (`openfeature`, its `internal`, `memprovider`) import only the standard library, so no other row
  is needed; the `*_mock.go` files that import `go.uber.org/mock` build only with the `testtools`
  tag (INT-069). The real demo branch needs the same row (UX test U15).

The owner's answers (OPEN_QUESTIONS.md):

- **Q1:** flagd in Docker beside Glas's `make run`, as U13 does; Kubernetes (U14) is optional.
- **Q4:** the owner's OAuth app `flagwire`, with device flow enabled; its client id, which is public,
  is 7.4's default: `Ov23lisKajwjYEp8f5xe` (2026-12-23). No client secret is used or kept.
- **Q5:** `ghcr.io/open-feature/flagd@sha256:a1b6de22ef4f8a4f10af2f9d0009ccef946d707d4211db342f0f2422778b764a`,
  from `docker buildx imagetools inspect` on the owner's Mac; spec section 10 names it. (v0.19.0
  exists too; the pin stays v0.18.2.)
- **Q23 to Q34**, twelve gaps found in the planning, each answered as the reviewing model leaned:
  `provider add`'s commit has no `Flags:` and `pr` counts only commits with `Generated-by:` and
  `Flags:` (so the demo's pull request is titled after `apply admin`); `sync flagd` warns on stderr
  for a non-boolean flag and keeps an existing flag's whole entry; `status` shows the flagd field
  on its plain line; `pr` falls back to every commit from `HEAD` when the base ref is nowhere, and
  has messages for a dirty tree and a missing remote; `apply` refuses gin routes, and chi's
  `Handle` gets `Gate`; where `deploy --file` shows; `toggle`'s missing-file message; `auth
  logout` always succeeds; `propose` waits 5 minutes a request and resends the model's reply with
  the problems; `provider add`'s output; a `go` statement on a function value. 5.1 to 7.8 say so
  (INT-070).

Also checked: chi v5.5.0 (the `chiapp` fixture's requirement), go-sdk v1.20.0, ofrep v0.1.7,
flagd v0.18.2 and go-keyring v0.2.8 exist as tags; `scan-jobs`, `apply-jobs`, `routers`, `pr`,
`flagd`, `deploy`, `provider` and `propose-llm` match the spec as it now reads, every
`$FAKEGITHUB_LOG` and `$FAKELLM_LOG` grep against the fakes' key order included. The scripts lint
(`TestScripts`) and the runner's own tests pass on a scratch copy.

## D-066 Tier 2 is planned: ten cards and Sprint 2's schedule (2026-12-13)

Tier 2's table became ten cards in `docs/PLAN.md`, written as S10's was (D-064): the functions to
reuse with their real signatures, read in the code as it is now (D-061), the traps tier 1 fell
into, the unit test to write first, what each session needs from the owner's machine and which
scripts run offline. The reviewing model proposed thirteen, splitting S17, S15 and S14 as S7 and
S9 had to be split after the fact; the owner chose fewer, bigger cards: S16, S17, S18, S19, S15,
S14 and S13 whole, S11 split into S11a (scan) and S11b (apply), as D-063 advised, and S12. The
sizes rest on S8 to S10-2: a command of about 200 lines whose card names its reuse and traps took
26 to 49 minutes (S10-2, S8); S9b's three hours came from digging its reuse out of a 300-line
function, which the cards now do for the agent. S17 (four scripts and two defects) is the
largest; its card orders the work so a stop at two hours leaves whole steps committed.

Carried defects, at most two a card (D-053): Q20 on S16 (D-060); D-064's two `status` defects on
S17; D-063's route-table defect on S12. The S10-2 review listed no others.

Predicted errors, planned away in the cards: writing `flagwire.toml` back through the TOML library
(it drops the comments) instead of editing the `providers` line; the flagd file replaced by a
rename (the toggle script's hard link and Docker's bind mount both need it rewritten in place);
`"draft": false` and `"temperature": 0` dropped by `omitempty`; chi's `r.Handle` reported twice,
once by the old syntactic `ServeMux` rule; a job's `anonymous` left out when false; anonymous jobs
numbered as Go numbers closures; `GET /repos/...` sent when `--base` is given; the real keychain
touched by a unit test; `auth` asking for a `go.mod`; a stale scan (D-062); one call per name
where an API takes them all (D-061).

The schedule is in PLAN.md: S16 to S19 by the sprint review on Mon 21 Dec, the demo path (40 of
56 if on time); S15, S14, S13, S11a, S11b and S12 from 22 to 30 Dec, with 24 to 26 Dec free and
31 Dec to 3 Jan as buffer. Cut first: S12, then S11b, then S11a, then S13; G2 (20 of 25) holds
while S11a is done. INT-071.

## D-067 The Sprint 1 checkpoint's finding (2026-12-13)

For the milestone, the checkpoint talk and the written deliverable (`docs/course/`), the owner
chose one finding made of three: fit every step to the about 34K tokens between two checkpoints,
through the load and inference settings (D-013, D-016, D-024, D-026, D-031, D-032, D-037), the
harness (D-027, D-032, D-048, D-062) and the slice size (D-047, D-053). The numbers come from
`score.csv`, `INTERVENTIONS.md` and the twenty session files: the four sessions sized by the
feature took 926 of 1,830 minutes and made 6 of the 31 tests pass; the owner stepped into a session
12 times in the first eight sessions and the three discarded starts, and 4 times in the twelve
since S7a.

## D-068 S16's check: `provider` passes and matches 7.6; two misses go to S18; S17's unit tests are part of its card (2026-12-19)

From the export (`ddada78`) and the owner's copy of the chat: 80 minutes (14:28:33 to 15:48:17),
eight checkpoints, 230 tool calls with four failed (three edits whose old text didn't match, one
read) and no denial, 62% of the generated tokens reasoning, two budget cuts. The card fit: Q20
committed 17 minutes in (`93bea06`), `AddProvider` at 45 (`52eff0a`), and
`provider/basic-add-ofrep` passed on its first run about 65 minutes in (`4d480aa` at 70);
unit tests
(`56c7253`), one `make score` (32 of 56), Result and `STATUS.md` (`c1da469`), the Notes
(`93d8c9a`). It ended at step 9. Four checkpoints said "Git is ahead of your Next step": each
came between writing code and updating the Notes, and the agent caught up from git each time. Six
thoughts ran over two minutes and both budget cuts came while it designed `AddProvider` and
`provider.go` in its reasoning, code included, against `AGENTS.md`; both built first time. It
copied the card's Reuse list into its Notes, every call matches it, and it still read `runApply` by
range four times and five other `apply_*.go` files to confirm the order and the output, about one
stretch.

| | S10-2 | S16-1 |
|---|---|---|
| Minutes | 26 | 80 |
| Checkpoints | 2 | 8 |
| Thoughts over 2 minutes, budget cuts | 1, 0 | 6, 2 |
| Reasoning share of generated | 60% | 62% |
| Tool calls (failed) | 85 (1) | 230 (4) |
| Lines changed (src, with tests) | about 300 | 752 |
| Score after | 31 | 32 |
| Interventions (in, after) | 0, 1 | 0, 2 |

Checked on the pushed commits with Go 1.24.7, the stand-in for `load.Load` and
`docs/review/fakego.sh` for steps 6 to 8: each commit alone is gofmt-clean, vets and passes its
unit tests; no fixture names or expected values in `src/`, no assertion weakened, no locked file.
On the binary: a `flagwire.toml` that doesn't parse, or says `providers = "env"`, makes every
command that reads it exit 1 before any change; `scan` works without the file and `init --force`
rewrites a broken one. `AddProvider` changes only the `providers` line, also for a multi-line
array, a comment after it, no spaces, single quotes, CRLF, a missing key and a commented line, and
fails before writing on what it can't place. `provider add ofrep` follows the card's order; its
preconditions, flags, branch rule, commit message (no `Flags:`), `setup_ofrep.go` and rollback
(verify exit 3, `go get` exit 1, a pre-commit hook exit 1) are right, and `apply`'s message is
unchanged.

Two misses, neither in a script:

- `apply`, `adopt` and `status` print `flagwire: scan module: flagwire.toml: ...`, where 5.1's line
  is exact: `freshScan` and `adoptScan` wrap `BuildDoc`'s error. The card asked for a Q20 unit
  test per command; the agent wrote two, for `config.Load` and `modelConfigured`, and the defect is
  in the three it didn't test. Removing the wrap gives the exact line for all three and fails no
  unit test (checked).
- 5.1's "`env` always": `provider list` prints the array as it is, so a file without the key
  prints nothing, though the card said "`list` prints `env`, then `ofrep`"; its own case "no
  flagwire.toml prints nothing" asserts that (D-064's lesson: a new test can pin a defect). And
  `AddProvider` turns `providers = []` into `["ofrep"]`.

S17 already carries two defects (INT-067), so it is full; the owner put both on S18, the smallest
card, each with a unit test, before the snippets (INT-072). And since S16 stopped at its script,
S17's "Done when" now names the card's unit tests as well (INT-073), the one change for the next
session, the owner's choice.

S17 against what S16 showed: S16 did about 750 lines in 80 minutes with every function and trap
named. S17 is about twice that (the two `status` fixes, `internal/flagd` with `Sync` and `Toggle`,
`sync.go`, `toggle.go`, the `flagd` field, `--k8s-configmap`) and has four scripts, so expect two
sessions: the first should reach `flagd/basic-sync` well inside the stop rule, and the second goes
on with the same card (D-066). Its Reuse names (`statusUses`, `statusFlag`, `statusDoc`,
`printStatus`, `defaultText`, `manifest.Write`, the raw `Flags` map, `config.FlagdFile`) all
match the code at `ddada78`. Its traps already say how to write the JSON byte for byte, which is
where S16 spent its long thoughts (`AddProvider`'s byte edits).

## D-069 S17's check: `flagd` passes and matches 7.7 and 6.8; two JSON misses go to S19; S18's tests take the scripts' inputs whole (2026-12-21)

From the export (`6d80225`) and the owner's copy of the chat: 87 minutes (08:54:22 to 10:21:13),
seven checkpoints, 226 tool calls with five failed (all edits whose old text didn't match, four of
them while trimming the Notes) and no denial, 59% of the generated tokens reasoning, four budget
cuts. The largest card fit in one session: the two `status` defects at 10 and 12 minutes
(`3a35d5d`, `49d6a18`), `internal/flagd` at 40 (`6778975`), `status`'s `flagd` field at 53
(`3f94158`), `flagd/basic-sync` passing at about 68 (`e33f676`, `83fb7ae`), `toggle` and the other
three scripts at 80 (`770b426`), one `make score` (36 of 56), Result and `STATUS.md` (`c5f3589`)
and the score row (`97f86ae`). It ended at step 9, with no intervention. It wrote every unit test
the card's "Done when" names (INT-073) and eight more. Against the card's Reuse list, it still
read `status.go` whole twice and `manifest.go` and `config.go` whole. Three of the four budget cuts
came while it designed `Sync`, `sync.go` and `toggle.go` with code in its reasoning, as in S16;
the fourth while it retyped its Notes, which went over the checkpoint's 6,000 characters three
times (about ten minutes of trimming, one rewrite of the session file).

| | S16-1 | S17-1 |
|---|---|---|
| Minutes | 80 | 87 |
| Checkpoints | 8 | 7 |
| Thoughts over 2 minutes, budget cuts | 6, 2 | 8, 4 |
| Reasoning share of generated | 62% | 59% |
| Tool calls (failed) | 230 (4) | 226 (5) |
| Lines changed (src, with tests) | 752 | 1,014 |
| Score after | 32 | 36 |
| Interventions (in, after) | 0, 2 | 0, 2 |

Checked on the pushed commits with Go 1.24.7 and the stand-in for `load.Load`: each commit alone
is gofmt-clean, vets and passes its unit tests; no fixture names or expected values in `src/`, the
only assertion removed is `TestStatusUses`'s old loop (the card's change), no locked file. The
`flagd`, `status` and `cli` scripts pass on the binary. Probes, on the binary and the package:
`undeclared` on the `sdks` fixture lists only the OpenFeature keys; an object default is one line;
`sync flagd` writes the bytes 7.7 asks for, keeps a known entry whole (targeting included) and
other top-level keys, removes stale flags, writes in place (sync too: same inode, a hard link sees
it), warns on stderr only, prints the lines in key order and `wrote <path>` as given, and with
`--dry-run` writes nothing; `status`'s field and plain line follow 6.8 and Q26; `toggle`'s checks
come in the card's order with Q30's and 7.7's messages, and it changes one line of a file it wrote;
a fake `kubectl` that logs its arguments and stdin sees two runs, no shell, `--context` first and
only when given, `--namespace default`, the absolute path, the first run's stdout as the second's
stdin, and a failing run exits 1 with its stderr. Mutation checks kill each defect fix and most of
the new tests' targets; `sync`'s in-place write and the command's sort of the lines aren't pinned
by any test.

Two misses, neither in a script, both `go-api`:

- JSON `null` makes `Sync` and `Toggle` panic (exit 2, a stack trace): `json.Unmarshal` sets a map
  to nil on `null`, so a `null` file and `"flags": null` panic in `sync`, and a flag entry `null`
  panics in `toggle`. `AGENTS.md`: no panics on bad input.
- `json.Marshal` and `json.MarshalIndent` escape `<`, `>` and `&`, also inside a `json.RawMessage`,
  so a kept entry's targeting (JSONLogic's `{"<": ...}`) comes back as `"\u003c"` and `$evaluators`
  strings as `\u0026`: 7.7 keeps the entry "as it is", and `toggle` then changes lines besides the
  one `defaultVariant`. Semantically the JSON is the same, so flagd still reads it; a person who
  edits targeting by hand gets it back escaped. The card's own trap said to write the file as
  `manifest.Write` does, and `manifest.Write` has the same escaping for a description with `&`:
  the reviewing model's advice carried it in. `manifest.Write` isn't carried (no card has room);
  the fix's helper can serve it later. An encoder with `SetEscapeHTML(false)` and
  `SetIndent("", "  ")` keeps both (tried before writing it into the card).

Not a defect but a gap: a non-boolean manifest flag already in the flagd file keeps its entry, with
only the warning; Q35 asks the owner whether 7.7 should say so.

S18 already carries S16's two defects (INT-072) and no later card touches `internal/flagd`, so,
the owner's choice, S19 carries both first, each with a unit test, one commit each (INT-074): S19
has no code planned if its scripts pass, and the demo's `sync flagd` and `toggle` run this code.

And one finding about tests: `6778975`'s `Sync` decoded `defaultValue` as a bool before checking
`flagType`, so the basic script's string flag would have failed; `TestSyncNew` passed because its
manifest left out the string flag's `defaultValue`, though the card said to use the basic
script's manifest. The agent's own `TestRunSyncFlagd` found it 27 minutes later (`e33f676`). So
S18's card names `TestK8sSnippet` on the script's own flagd file, its final newline included (the
trap the snippet has), and says a unit test takes the script's input whole; it also points at
`runToggle`'s way of resolving the file, which S18's command repeats (INT-075). This is the one
change for the next session.

S18 against what S17 showed: S17 did about 1,000 lines in 87 minutes with every function and trap
named; S18 is two small fixes (the card names the lines) and two templates compared with `cmp`,
about half that, so one session. Its Reuse (`freshScan`, `adoptScan`, `runProviderList`,
`config.AddProvider`, `config.Load`, `registerDir`, and now `runToggle`) matches the code at
`6d80225`. The schedule slipped four days (S17 ran on the sprint review's day); the review's 40 of
56 needs S18 and S19.

## D-070 S18's check: `deploy` passes and matches 7.8; S19 takes three defects, since its scripts pass already; the whole suite now runs at a review (2026-12-22)

From the export (`3c82698`) and the owner's copy of the chat: 36 minutes (10:04:16 to 10:40:16),
three checkpoints, 130 tool calls with five failed (two reads right after a checkpoint, three edits
of `STATUS.md` whose old text had one space too many) and no denial, 52% of the generated tokens
reasoning, no budget cut. The two D-068 defects were in at 10 and 15 minutes (`576151f`,
`78e133a`), both snippets and the command at 28 (`676372a`), `TestK8sSnippet` at 30 (`aa3ad48`),
one `make score` (38 of 56), Result and `STATUS.md` (`d6f2314`) and the score row (`d84ffbe`). It
ended at step 9 with no intervention: the shortest tier 2 session, and the first with no budget cut.

| | S16-1 | S17-1 | S18-1 |
|---|---|---|---|
| Minutes | 80 | 87 | 36 |
| Checkpoints | 8 | 7 | 3 |
| Thoughts over 2 minutes, budget cuts | 6, 2 | 8, 4 | 1, 0 |
| Reasoning share of generated | 62% | 59% | 52% |
| Tool calls (failed) | 230 (4) | 226 (5) | 130 (5) |
| Lines changed (src, with tests) | 752 | 1,014 | 325 |
| Score after | 32 | 36 | 38 |
| Interventions (in, after) | 0, 2 | 0, 2 | 0, 2 |

Checked on the pushed commits with the real loader (below): each commit alone is gofmt-clean, vets
and passes its unit tests; no fixture names or expected values in `src/`; the only assertion
changed is the "prints nothing" case the card names; no locked file. Probes on the binary: every
command that reads a bad `flagwire.toml` prints 5.1's line and exits 1; `provider list` prints
`env` first for no key, `[]`, `["ofrep"]` and `["ofrep", "env"]`; both snippets match the goldens
byte for byte and parse as YAML, the ConfigMap's value equal to the file; `--file`, `flagd_file`
and `--dir` work; a file with no final newline, a blank line, a tab or `%s` comes out as 7.8 says;
a missing file, no `init` and wrong arguments give exits 1, 4 and 2 with nothing on stdout. A file
whose first line starts with spaces gives a ConfigMap that isn't valid YAML (the golden's `|` has no
indentation indicator); flagwire never writes such a file, so it stays.

Two findings, neither in a script:

- `deploy.go` has no unit test, against `AGENTS.md`'s "every new file of code gets a `_test.go`".
  Mutants that ignore `--file`, `flagd_file` or `--dir`, or accept a third argument, pass every
  test and script. The card's "Done when" named the package's two tests and not the command's, and
  the agent wrote what it named, as in S16 (D-068).
- An absolute `--file` lands under the module: `sync flagd --file /tmp/x.json` writes
  `<module>/tmp/x.json` and prints `wrote /tmp/x.json`. It is S17's code, missed by its review; 7.7
  didn't say, and S18's card told the agent to copy it. Q36: absolute paths are used as they are.

The owner's rule for S19: it may carry a third defect if its own task is small. It is: both
`e2e-glas` scripts pass on S18's code and the real Glas v0.1.0, with only `go get`, `go mod tidy`
and one `go list` stood in for, and so do the demo's `provider add ofrep`, `sync flagd`, `toggle`
and `status`. So S19 is the three defects (INT-076), about 250 lines with their tests in a scratch
copy, less than S18. Writing them there first changed the card three times: the package's errors
need an exported `ErrBadFile` for the commands to name the file; a helper that replaced
`loadFlagdVariants`'s arguments compiled and broke its test, so the card keeps them; and the
mutants above die to `TestRunDeploy`. None of that code is in the repository.

The card also had a check that couldn't work: without `FLAGWIRE_GLAS_DIR` both scripts are skipped
and `make test` prints `ok`, never `SKIP`, so a session started without the variable would have
looked done. The card now puts the variable in front of each command and says what the score table
must show. This, with `TestRunDeploy` named, is the one change for the next session.

**The whole suite at a review.** `proxy.golang.org` is still blocked, but GitHub isn't:
`docs/review/modproxy.py` packs the `golang.org/x`, `go.uber.org` and `go.yaml.in` modules from
their own GitHub repositories into a file proxy, and `go mod verify` finds them equal to
`go.sum`'s hashes. The real loader builds, and every acceptance script runs: 38 of 56, the owner's
score with the same 16 failures. `docs/review/glasgo.sh` does the same for Glas.

**The reviewing model changed:** this review is by Claude Opus 5.6 (`claude-opus-5-6`), the earlier
ones by Opus 5.5 as their records say. It doesn't touch the coding agent's set-up, but reviews from
S18 on may find different things (`docs/STACK.md`, `docs/AI-USE.md`).

## D-071 S19's check: Glas passes and the three defects are fixed, but for one message; a skipped run read as a lost score; S15 carries two small fixes (2026-12-22)

From the export (`2521208`) and the owner's copy of the chat: 66 minutes (11:18:04 to 12:23:56),
five checkpoints, 170 tool calls with two failed (edits of `STATUS.md` with one space too many) and
no denial, 67% of the generated tokens reasoning, one budget cut. The defects first, one commit
each: JSON `null` at 20 minutes (`60e0a4e`), HTML escaping at 30 (`4836515`), absolute paths with
`TestRunDeploy` at 53 (`3bbfbcf`); then both `e2e-glas` scripts (15 seconds, so they ran), `make
score` (40 of 56), Result and `STATUS.md` (`a18793f`). It ended at step 9 with no intervention.

| | S17-1 | S18-1 | S19-1 |
|---|---|---|---|
| Minutes | 87 | 36 | 66 |
| Checkpoints | 7 | 3 | 5 |
| Thoughts over 2 minutes, budget cuts | 8, 4 | 1, 0 | 3, 1 |
| Reasoning share of generated | 59% | 52% | 67% |
| Tool calls (failed) | 226 (5) | 130 (5) | 170 (2) |
| Lines changed (src, with tests) | 1,014 | 325 | 451 |
| Score after | 36 | 38 | 40 |
| Interventions (in, after) | 0, 2 | 0, 2 | 0, 4 |

**38 or 40.** The owner's `make score-update` after the session said 38 with `skipped: 2`, the
agent's `make score` 40 with `skipped: 0`, on the same code. `FLAGWIRE_GLAS_DIR` was exported in the
shell that started OpenCode and not in the one that ran `make score-update`, so the two `e2e-glas`
scripts were skipped. Run here both ways: 38 and `skipped: 2` without it, 40 and `skipped: 0` with
it (the two scripts with `glasgo.sh`, 78 and 107 seconds), and the same 16 failures. So 40 stands.
The variable depended on the owner's memory; now the `Makefile` finds `/tmp/glas-v0.1.0` by itself,
says so before the table when it isn't there, and `make glas` puts it there (INT-081). The ratchet
hadn't risen either, since a skipped test doesn't count as passed: `e2e-glas`'s two tests are in it
now, written by the score tool from this review's results.

Checked on the pushed commits with the real loader: each commit alone is gofmt-clean, vets and
passes its unit tests; nothing of Glas in `src/`; no assertion removed; no locked file. The probes
and what the tests miss are in the session file's Verdict. Two defects, neither in a script:

- `sync flagd` doesn't name the file when its JSON is broken or an entry has the wrong shape (7.7).
- `deploy.go` has a second flag parser, `splitArgs`. `TestRunDeploy`'s helper passed flags to
  `runDeploy` without parsing them, which `Run` does before any command; the agent had found
  `splitFlags` and chosen to call it when a checkpoint came, with Notes 16 minutes old. Then it
  changed `src/` to make its own test pass. Nothing a user sees is wrong: the parser never finds a flag,
  except after `--`.

No later card touches this code. The owner's choice: S15 carries both, first, with the tests that
S19's survivors ask for (INT-078).

**The one change for the next session** is a rule in `AGENTS.md` (INT-080, the owner's choice): a unit
test the agent wrote can be wrong, so before it changes `src/` for one, it runs the same command with
`bin/flagwire`. In S19 that shows in a second that `deploy snippet compose --file x` already works.

**S15 against what S19 showed.** The card's design was written out in a scratch clone and thrown
away: all three `pr` scripts pass with it, in about 460 lines in five files. With tests and the two
defects that is about 900 by estimate, near S17's size: one session, with less room than S18 or S19
had. It changed the card in these places:

- `make test T=pr` isn't only `pr`: `T` is a regular expression, so ten scripts of four features ran,
  three of them S13's failures; S9a's agent took such failures for its own (INT-052). The card gives
  `T='pr$$'`.
- `gitx.run` mixes stderr into the output the card has the agent parse.
- The scripts check two of 7.5's refusals by exit code only, so the card names a test for the texts.
- Two gaps in 7.5, now Q37: a branch with no flagwire commit, and a flag that `flags.json` no longer
  has. The owner's choices: refuse before pushing, and leave the flag out (INT-079).
- A remote's URL may hold a token, which 7.5's message would have printed, against section 4. The
  user and password are ignored now; the reviewing model settled this one, since section 4 already
  decides it.

Not carried, only noted: the harness's "Git is ahead of your Next step" also fires for a commit the
Notes name, when Next step was rewritten just before the commit (40 seconds in S19), and a
checkpoint doesn't carry Result, so the agent ran `make score` again (about two minutes and one more
row).

## D-072 S15's check: `pr` passes and matches 7.5 but for two small defects; its unit tests lost the card's inputs; the card may be re-read after a checkpoint (2026-12-23)

From the export (`717725a`) and the owner's copy of the chat: 138 minutes (09:21:36 to 11:39:12),
twelve checkpoints, 391 tool calls with nine failed (one denied `cd ..`, eight edits whose text
didn't match), 61% of the generated tokens reasoning, one budget cut. The defects first, one commit
each (`45c83cc` at 20 minutes, `c10aef3` at 33), then the card's five files in its order: the body
(`4095281`), the client (`9fe047c`), the token (`0d57b44`), git (`b493135`), the command's refusals
(`7c705b7`) and the command (`6fef2fe`, at 123 minutes). `make score`: 43 of 56, `skipped: 0`;
Result and `STATUS.md` (`dc660c5`, `d06cd29`). It ended at step 9 with no intervention, the owner
away for part of it. All three `pr` scripts passed at 11:18, three minutes before the two-hour mark,
so D-053's stop rule didn't apply.

| | S18-1 | S19-1 | S15-1 |
|---|---|---|---|
| Minutes | 36 | 66 | 138 |
| Checkpoints | 3 | 5 | 12 |
| Thoughts over 2 minutes, budget cuts | 1, 0 | 3, 1 | 8, 1 |
| Reasoning share of generated | 52% | 67% | 61% |
| Tool calls (failed) | 130 (5) | 170 (2) | 391 (9) |
| Lines changed (src, with tests) | 325 | 451 | 1,350 |
| Score after | 38 | 40 | 43 |
| Interventions (in, after) | 0, 2 | 0, 4 | 0, 4 |

It is tier 2's longest session and its largest: per changed line it was the quickest of the three.
D-071 estimated 900 lines; the code came out as planned (630 in five files) and the tests larger
(670).

Checked on the pushed commits with the real loader: 43 of 56 here too (41 in the whole suite, the
two `e2e-glas` scripts with `glasgo.sh`), the same 13 failures as the owner's, all of cards not
started; each commit alone is gofmt-clean, vets and passes its unit tests; no assertion removed, no
locked file, nothing of the fixtures in `src/`; CI is green. Both S19 defects are fixed as the card
asked, and the mutants that survived S19 die: each of the five encodes escaping, `./` before an
absolute path, an absolute path joined in the four commands, `--app` and `--image` ignored. The
probes of `pr` are in the session file's Verdict. What they found:

- **The GET's failure is swallowed.** `pr` takes `main` when GitHub can't be asked for the default
  branch: after a 500 the pull request opens against `main` whatever the repository's branch is, and
  with a rejected token the branch is pushed before anything says so. 7.5's "else `main`" allowed
  it. The owner's choice (Q38): stop before the push, and `main` only when the answer names no
  branch.
- **A password can be printed.** `sanitizeURL` returns a URL that `url.Parse` refuses as it is
  (`https://oauth2:glpat%SECRET@gitlab.com/...`), against section 4. The card said so itself ("when
  it doesn't parse, keep it as it is"), written with `git@github.com:...` in mind: the reviewing
  model's mistake, not the agent's.
- `Token()` looks in `os.UserConfigDir()` without `flagwire/` (7.4). S14 rewrites it, so this is
  part of its first step.
- `flagwire pr foo` opens the pull request, where section 4 says exit 2. So do `init`, `scan`,
  `propose`, `status` and `version` since tier 1, which no review had probed. It goes to S13, whose
  `propose` is one of them.
- `CheckClean` copies the loop of `apply`'s dirty check, which reads `git status` with stderr mixed
  in: a warning of git's makes a clean tree dirty, in `apply` since S7g. It goes to S11b.

**What the tests miss.** Of 52 mutants, 18 survive the unit tests and the scripts (one can't
matter), 13 of them in the 21 of `runPR` alone: the remote's name, the commit range, `env_prefix`, a
flag that is gone, a failed push or POST. The card had named the tests and their inputs. Five of the
ten lost some: `TestPRBodyBasic` doesn't use the basic script's, `TestFlagwireCommits` has no commit
with `Generated-by:` alone, `TestRunPRRefuses` checks three of six refusals and no request,
`TestPRRepo` has no GitHub URL with a token, and `TestToken` tests a function with another
signature. The Notes had most of these before the first checkpoint and lost them when they were cut
to 6,000 characters; later the agent argued that after a checkpoint it may re-read the spec but not
the card (at 09:55, for 81 seconds). The same cuts cost it the signatures the card gives: from 10:26
to 10:55 it looked them up in three stretches, one of which made nothing and another only new Notes.
Shortening the Notes took about 13 minutes of thinking.

**The one change for the next session** (INT-085, the owner's choice): after a checkpoint the agent
may read the card's lines its Notes cite, once, as it may the spec's; the Notes cite the card
instead of copying it. `AGENTS.md` and the checkpoint's text say so. The text was tried by running
the plugin's compaction hook on a scratch clone with this session's Notes.

**S14 against what S15 showed.** The card's design was written out in a scratch clone and thrown
away: the three `auth` scripts pass with it, in about 400 lines in four files, and `pr`'s still do.
It changed the card in these places (INT-082):

- `Token()` reading the keychain breaks two of S15's unit tests: neither sets
  `FLAGWIRE_KEYRING=file`, so they would read the machine's own keychain, which CI doesn't have, and
  a test of `logout` would delete the owner's login. go-keyring's `MockInit` in each package's tests
  settles it; `TestMain(m *testing.M)` can't, since `cli_test.go` has a test of that name.
- The keychain's entry must hold the login too, which 7.4 didn't say; and storage that can't be read
  isn't "not logged in". The reviewing model settled both, 7.4 says so now (INT-084).
- `go mod tidy` drops the library until something imports it, and adds `golang.org/x/sys`; the four
  licences are read and in `docs/LICENSES.md`, so the agent doesn't have to.
- Q4's client id came after the check, before S14 started: it is in D-065 and in the card (INT-086).
  With it, `auth login github` alone reaches the real GitHub, so the card says how tests avoid that.
- `TestRunPR`, a table over a bare repository and an `httptest` server without any Go code, kills
  every surviving mutant of `runPR` but one, in 140 lines.

Not carried, only noted: with `log.showSignature` set in the user's git configuration, a signed
commit's title comes out as `No signature` (`gitx.Log`); the GitHub client has no timeout; a 201
without `html_url` prints `opened `. In the script's failed `cmp`, the agent took the wanted lines
(`+`) for its own for some minutes. Two commits wrap their `Tests:` line, which ends git's trailer
block there.

## D-073 S14's check: `auth` passes and matches 7.4 but for two small defects; CI was red; the checkpoint carries the card (2026-12-26)

From the export (`4d03914`) and the owner's copy of the chat: 169 minutes (12:18:10 to 15:07:34),
twelve checkpoints, 348 tool calls with nine failed (eight edits, five of them of its Notes, whose text
didn't match, and one denied `rm -rf "$tmp"`), 61% of the generated tokens reasoning. The defects first
(`b83c165`, 22 minutes in), `TestRunPR` (`ef6b024`, 93), then the card's five steps in its order:
storage (`96bb759`, 102), `User` (`1374b18`, 104), the command (`ede47d3`, 130), `--with-gh`
(`e5518e9`, 157) and the device flow (`6c18dd7`, 158). `make score`: 46 of 56, `skipped: 0`; Result and
`STATUS.md` (`3606f8b`). It ended at step 9 with no intervention. `auth/basic` first passed at
14:21, three minutes past the two hours of D-053's stop rule; nobody stopped it, and all three scripts
passed by 14:44.

| | S19-1 | S15-1 | S14-1 |
|---|---|---|---|
| Minutes | 66 | 138 | 169 |
| Checkpoints | 5 | 12 | 12 |
| Thoughts over 2 minutes, budget cuts | 3, 1 | 8, 1 | 20, 12 |
| Reasoning share of generated | 67% | 61% | 61% |
| Tool calls (failed) | 170 (2) | 391 (9) | 348 (9) |
| Lines changed (src, with tests) | 451 | 1,350 | 1,595 |
| Score after | 40 | 43 | 46 |
| Interventions (in, after) | 0, 4 | 0, 4 | 0, 4 |

Checked on the pushed commits with the real loader: 46 of 56 here too (44 in the whole suite, the two
`e2e-glas` scripts with `glasgo.sh`), the same ten failures as the owner's, all of cards not started; no
assertion weakened, no locked file, nothing of the fixtures in `src/`. S15's two defects are fixed: a
401, a 404, a 500 or no server on the GET stops `pr` before the push, and no URL that 7.5 names prints a
password. The mutants of `runPR` that survived S15 die, but the one for other SDKs' uses. The probes of
`auth` are in the session file's Verdict. What they found:

- **Two unit tests depend on the machine, so CI was red.** From `96bb759` on, `TestRunPRRefuses`
  asks the keychain for a token, since `pr` does now. The card says to put `keyring.MockInit` in both
  packages' tests and why; the agent put it in `internal/auth` alone. The line was in its Notes and in its
  plan for `auth_test.go`; after the next checkpoint it wrote that file with `FLAGWIRE_KEYRING=file` for
  its own tests, and the line was gone. `make check` can't show it on the owner's Mac, which has a
  keychain with nothing of flagwire's in it, until he logs in (U11). The owner's routine didn't look at
  CI, so the red run wasn't seen; it does now (`docs/REVIEWING.md`). The second is the card's fault:
  it asks for `TestDefaultDir` with `HOME` replaced, but on Linux `XDG_CONFIG_HOME` comes first, GitHub's
  runners set it, and the test wrote its `credentials.json` there. The reviewing model read only the
  first failure in the log, so its first push, `979592e`, was red as well.
- `auth logout github` with `FLAGWIRE_KEYRING=file` and no config directory deletes `credentials.json`
  in the current folder.
- JSON without a token (`{}`, `null`) is `logged in as ` with no name in `auth status`, and "not logged
  in" in `pr`.

No later card touches `auth`. The owner's choice: the reviewing model fixes all three with their tests
(INT-087, `c4ff286` and `0bcaff5`). Of 52 mutants of S14's code, 22 that matter survived its unit tests and the
scripts, eight of them on storage that can't be read: the card's trap had that rule, and its "Done when"
had no test for it. INT-087's tests kill those and five more.

**Where the time went.** 291 thoughts, 142 of the 169 minutes.

- `TestRunPR`, the 140-line table the card asked for with the defects, took 71 minutes and came out at
  323 lines. The agent wrote the file out in its reasoning five times, in part or whole, and each time the
  budget cut it before anything reached a file. When it was in a file, all but three cases failed on
  `flags.json`, whose format the agent had guessed (`{"old":true,"new":false}`): the card says "`old`
  (true) and `new` (false)", and the rule against reading a file it isn't about to change kept it from looking. More than
  half of the slice's first two hours went into a test for the slice before.
- About 30 minutes of thinking went into shortening the Notes, against 13 in S15. INT-085 allowed the
  card to be re-read so that the Notes need not copy it; the agent copied it all the same (8,610
  characters in the first version) and then cut it in some fifteen edits. Re-reading did help: before the
  commit it found the case `flagwire-two`, which its Notes had lost.

**The one change for the next session** (INT-088, the owner's choice): every checkpoint carries the
slice's card itself, whole, after the Notes, so there is nothing to copy and nothing to lose. The
harness takes it from `docs/PLAN.md` by the slice in the session file's name; `AGENTS.md` and the
reminder about long Notes say so. S14's card would have been 9,005 characters, S13's is 7,745, the
others about 3,000. Tried by running the plugin's hooks on a scratch clone with S14's Notes for S14, S13,
S11b and a slice without a card.

**S13 against what S14 showed.** The card's design was written out in a scratch clone and thrown away:
the three `propose-llm` scripts pass with it, and the tier 1 ones still do, in about 240 lines. It
changed the card in these places (INT-090):

- `config.Config.LLM` is nil when only the variables are set, as in every script: the card's "`LLM`
  (`BaseURL`, `Model`), overridden by" would have been a panic.
- The scan has boolean command-line toggles too (`flag:verbose`). A model that puts one in a feature
  leads to `run flagwire adopt --key noise verbose`, which `adopt` refuses. 7.3 sends the boolean `env`
  toggles alone now, as the heuristic uses (settled by the reviewing model).
- `{}` and `null` decode to no features at all, which would count as a valid, empty answer; a 200 that
  isn't a chat completion; a description with a line break in the plain listing. 7.3 says what each is
  (INT-089, settled by the reviewing model).
- A model configured by half (Q39). The owner's choice: exit 1 and name what is missing.
- The card gives the problems' exact lines, the types with their fields, and each unit test with its
  inputs; `propose` moves out of `commands.go`.

Not carried, only noted: `auth status --with-gh` takes a flag it doesn't use; `gh` missing ends in `: `;
GitHub answers a disabled device flow on the first request with a 400 (its changelog of 2022-03-02), not
while polling as S14's card said, and flagwire prints that answer's JSON as it came; a 200 with an error
there would print an empty code; no request has a timeout but the ones S13 adds; `flagwireCommits` in
`pr_body.go` is called by its test alone.

## D-074 S13's check: `propose` with a model fits and matches 7.3; four small leftovers fixed; S11a's card from a trial (2026-12-30)

From the export (`f87f44b`) and the owner's copy of the chat, read whole: 105 minutes (09:20:03 to
11:05:18), eight checkpoints, 217 tool calls with two failed (both edits of `STATUS.md`), 64% of the
generated tokens reasoning. The defect first (`85d6c81`, 14 minutes in), then the card's four steps in
its order, a file each: `chat.go` (`55c0a63`, 22), `validate.go` (`c91c4bb`, 31), `model.go` and the
prompt (`6ce7f5a`, 51), `propose.go` (`ba0c687`, 89). `make score`: 49 of 56, `skipped: 0`; Result and
`STATUS.md` (`ed41582`). It ended at step 9 with no intervention, and CI is green on the owner's push.

| | S15-1 | S14-1 | S13-1 |
|---|---|---|---|
| Minutes | 138 | 169 | 105 |
| Minutes thinking | – | 142 | 75 |
| Checkpoints | 12 | 12 | 8 |
| Thoughts over 2 minutes, budget cuts | 8, 1 | 20, 12 | 11, 4 |
| Reasoning share of generated | 61% | 61% | 64% |
| Tool calls (failed) | 391 (9) | 348 (9) | 217 (2) |
| Lines changed (src, with tests) | 1,350 | 1,595 | 1,283 |
| Score after | 43 | 46 | 49 |
| Interventions (in, after) | 0, 4 | 0, 4 | 0, 3 |

Checked on the pushed commits with the real loader: each commit gofmt-clean, vetted and its unit tests
passing without a keychain and with nothing written outside their folders; 49 of 56 here too (47 in the
whole suite; the two `e2e-glas` scripts with `glasgo.sh`, on the fixed code), the same seven failures as the owner's, all
of cards not started. No assertion weakened: one old subtest expected the placeholder for this slice, and
now expects 7.3's message. The probes, some sixty runs against a fake server, are in the session file's
Verdict.

**INT-088 worked.** The card came whole and unchanged in all eight checkpoints. The first Notes, written
before the first checkpoint, copied it all the same; they were cut once, before step 4, in about two minutes of
thinking against S14's thirty, and every unit test kept the card's inputs but one: ids that come
unsorted, which no test had.

**What the probes and mutants found.** No later card touches this code; the owner's choice: the
reviewing model fixes it (INT-091, `0832f28`).

- A password in the base URL (`http://user:password@host/v1`) was printed in `cannot reach the model at`,
  as the card said ("print it as configured"), against section 4. So was a key the server repeats in its
  own error. 7.3 says now what `<base_url>` and `<reason>` are.
- LM Studio's errors are often a string, `{"error": "..."}`, and a path it doesn't know (a base URL
  without `/v1`) is a 200 with one: `propose` said `no choices in the reply` or `HTTP 400`. The reason
  has the server's words now, once and on one line, without Go's `Post "http://...":` around it, and
  `no answer in 5m0s` instead of `context deadline exceeded`.
- For an answer of the wrong JSON type, the model was told `cannot unmarshal array into Go value of type
  struct { Features []struct {...`; now `got a JSON array`.
- Of 65 mutants, 29 survived the unit tests and the scripts, about 20 that matter: an empty prompt, a
  schema that isn't strict or requires nothing, a fixed model name, the reply not sent back as it came,
  filtering the toggles in place, the time limit. The code is right on all of them; three are traps of the
  card that its "Done when" gave no test, against this file's own rule (D-073). With `TestAskRequest` and
  a few more cases, 5 of 76 survive (the fixed code's own included), none of them on a rule of 7.3.

**Where the time went.** Step 4, moving `runPropose`, took 38 of the 105 minutes. The card said "move it
with its three helpers": there are two. The agent looked for the third in seven thoughts, eleven
minutes with what else was in them, and read `commands.go`, `cli.go` and `config.go` again in each
stretch. The card didn't say either that an old subtest expected the placeholder. The last 16 minutes went
into `STATUS.md`: two edits with three spaces for two, and five minutes on which day S11a falls. It wrote
most files out in its reasoning before writing them, as always; that is most of the eleven thoughts over
two minutes.

**The one change for the next session:** the dates are no longer the agent's to keep. `STATUS.md` has a
"Schedule" section that the reviewing model keeps, and "Next" is the order alone. `AGENTS.md`, the
harness and the settings stay as they are, as the owner asked. For the cards: a count or a name in a card
is checked with `grep`, and the card says which existing tests change, or that none do.

**S11a against what S13 showed.** The card's design was written out in a scratch clone and thrown away:
its three scripts pass, and the tier 1 ones still do, in about 150 lines. It changed the card (INT-092):

- After S11a the model gets jobs as well, so the slice has a third step: the prompt's first sentence
  names them, and anonymous jobs are left out of what is sent, as the heuristic leaves them out: their
  ids move when another one is added above (7.3, settled by the reviewing model).
- Two `main` packages both have `main.main.func1`, so `#2` applies to anonymous jobs too (7.1). A
  generic function called with its type is an `*ast.IndexExpr`; a promoted method has its own type's name.
- `Describe` and the row of the plain listing with their exact text, and each unit test with its inputs.
  No existing test has to change.

**Found on the way, for S11b (INT-093).** `apply` and `adopt` don't roll back when steps 2 to 5 fail:
with a file where `internal/flags/` should go, `apply` exits 1 with `flags.json` changed, and the next
run refuses the dirty tree. `provider add` does it right. 6.5 named only steps 6 to 8. It is S11b's
second small defect. Until S11b, `apply` on a job fails the same way, with a parse error.

**The prompt (the owner's review, after U10).** `propose.v1.md` says what the card asked. Two things to
look at with U10's answers: it leans on "the JSON object the schema requires" and "the schema's pattern",
and a server that enforces a schema while the model writes need not show it to the model, so a server
that ignores `response_format` gets no field names at all; and "a thing a team would switch on or off
together" is the only help on how big a feature should be. U10 has exact commands now, for `shop`,
`lectures` and Glas, and saves both groupings: that is the experiment's fifth question.

Not carried, only noted: `propose` reads `flagwire.toml` twice; keys of the answer match without regard
to case (`"Features"`), as `encoding/json` does; an HTTP error whose body isn't JSON shows the status alone.

## D-075 U10: the model's own step works; `propose` lists what a feature holds, and flagwire gets a terminal look (2026-12-30)

The owner ran U10 with the model of `docs/STACK.md` in LM Studio, prompt v1, on `8891202`, one run a
module. From his terminal output and LM Studio's server log. This answers `docs/EXPERIMENT.md`'s fifth
question, on a small sample: three modules, `temperature` 0.

| | shop | lectures | Glas |
|---|---|---|---|
| Candidates that the heuristic keeps, toggles it takes | 5, 2 | 8, 2 | 27, 0 |
| Requests until a valid answer | 1 | 2 | 1 |
| Seconds, `propose` in all | 34 | 54 | 44 |
| Prompt, answer tokens (reasoning) | 773, 1,009 (826) | 950, 1,023 (794); 1,181, 639 (443) | 2,702, 1,208 (764) |
| Features: model, heuristic | 5, 5 | 6, 7 | 6, 6 |

- **How often is the first answer valid?** Two of three; all three with one retry, and no fallback. The
  one refused answer put the ids of two toggles under `candidates` as well as `toggles`. flagwire named
  both, and the second answer, 20 seconds later, was right.
- **How does it compare with the heuristic?** The groups are the heuristic's with sense added. On Glas:
  `login` and `logout` are one feature, `auth`; `/join` and `/r/{code}` are `participants`; `admin` (6) and
  `host` (14) are the same. On lectures, `LECTURES_DEBUG` is with `/debug/vars` and `LECTURES_QA` with
  `/qa`, which the heuristic keeps apart. Its descriptions say what the routes do. Worse: `/version` and
  `/metrics` are features of their own, which the heuristic leaves out (6.4 rule 1) and the prompt doesn't
  name. The owner has no preference between the two.
- **The model doesn't see the schema.** In every answer its reasoning guesses at it ("I don't have the
  exact key pattern"): LM Studio only holds the answer to it. The answers fit because of that. A line in
  the prompt on which ids go where would likely have saved the retry. The owner's decision: the prompt is
  fine as long as it works, so v1 stays, but for the sentence S11a needs for jobs.

**What the owner found.** Clarity 2.5 of 5: no lines, arrows or colours, nothing that shows what is past
and what runs now; `propose` waited up to 54 seconds without a word. And its list didn't say which routes a
feature holds. His choice:

- `propose` lists each feature's candidates and toggles under it, and ends with what to run next (6.4).
  Plain text, so a pipe has it too. S11a builds it as its fourth step (INT-094).
- The look on a terminal is a slice of its own, S20 (INT-095): section 4 has the rule. Tried in a scratch
  clone with the model's real answer: about 120 lines give colour, rules and steps to `propose` and `apply`,
  every script that passed still passes, since the harness reads pipes with `NO_COLOR=1`, and one unit test
  changes, for the list. No locked script can see the look, so the owner's eyes are its test.
- S20 comes after S11b and before S12 (settled by the reviewing model): the demo is on a terminal, S11a
  already gives G2 its 20 of 25, and S12 is the first card to cut. That leaves S12 the last buffer day.

## D-076 S11a: jobs are candidates; a test's input goes into the card as code (2026-12-30)

The check of S11a, from the export, the owner's chat copy, the commits and probes of the binary. The whole
suite gives 52 of 56 here too. S11a ran 96 minutes to step 9, 66 of them thinking, with 8 checkpoints, five
budget cuts and no intervention; S13 took 105, 75, 8 and 4. It took the card's four steps in order, a commit
each, and wrote all seven unit tests. The card's names and numbers were right this time, and only the one
existing test that it named changed.

**What the probes found.** Jobs match 7.1, the proposals 6.4 and what is sent 7.3, and nothing else changed
on the fixtures and Glas. The reviewing model fixed what didn't fit, as the owner asked (INT-096):

- `go err.Error()` made `scan` panic, and with it `propose`, `apply`, `adopt` and `status`: the predeclared
  `error`'s method is the one `*types.Func` without a package. The agent had written the check for it in its
  reasoning, and left it out of the file.
- `go f[string, int](x)` is an `*ast.IndexListExpr`: the target kept the types. The card named
  `*ast.IndexExpr` alone, for it was tried with one type. `func` had the same gap for a receiver with two
  type parameters, since S2.
- `#2` didn't follow the files' order (6.3.2, 7.1), for routes since S3: the go command lists a package after
  those it imports, so a new import could swap two ids. `load.Load` sorts the files by path now.
- Of 23 mutants of the session's code, 10 survived its unit tests and 9 of those the scripts too. The code is
  right on all of them. Six were rules of the card without a test, against this file's own rule (D-073):
  generated files, the flags package, a file without types, the document's order, a job with an empty key and
  the description that `apply --key` gives a job. The first five have tests now; the last is in S11b's card.

**Where the time went.** The first line of `src/` came after 30 minutes, the first commit of it after 55; the
other four took 30 more.

- Seven of the eight thoughts over two minutes, 18 and a half minutes in all, went over the same two details
  of one test, in whole or in part. The card gave `TestJobTargets` its files as fragments in a sentence:
  "`go h(1)` (`h` a variable), `func() {}()` and `go (func() { go func() {}() })()`". Is the middle one a
  `go` statement whose `go` was dropped? It is the call that must not count; the agent decided that it was
  a shorthand and left it out. And two `init` functions give `func1` and `func2`, while 7.1 said "in that
  function from 1", which gives `func1` twice. 7.1 says now that a file's `init` functions count as one.
- Its Notes' Next step stayed "read the spec and the scripts, run the tests" for 30 minutes. After the
  checkpoints at 12:11 and 12:15 it did that again, whole, and wrote nothing: nine minutes. The harness says
  that a stretch made nothing when nothing changed and nothing ran, and here a test ran each time.

**The one change for the next session** is in the card: a unit test's input file is a code block, and what
is odd in it says why it is there. The settings and `AGENTS.md` stay as they are, as the owner asked.

**The harness, the owner's choice after the review (INT-099).** A build or a test counts as progress only when
it runs on code that it hadn't run on yet: when `src/` has changed since the run before it. A test after a build
of the same code still counts once. The checkpoint's words fit both causes now: a Next step that is done
already is replaced by the next code to write, one that is too big is split. And a call counts as a run only
when it is a shell call: Notes that said "run `make test`" counted before. Replayed through the plugin's two
hooks in a scratch repository, S11a's second and third stretch are "made nothing", once and twice in a row,
and the one that wrote code starts the count again; before the change all of them passed. The limit stays
three in a row, so S11a wouldn't have been ended.

**`propose`'s list.** The owner finds it easier to read, from the example in S13's review; he hasn't run
flagwire since S11a, so U10's clarity (2.5) isn't rated again yet.

**S11b against what S11a showed.** The card's design was written out in a scratch clone and thrown away: both
scripts pass, the tier 1 ones still do, no existing test changes, and 16 of 17 mutants die in the card's unit
tests; the one left isn't a rule of the spec. About 170 lines of code in four steps, as many as S11a. It
changed the card (INT-097):

- "Every `failf` between `applyManifest` and step 6 becomes `rollback`" was wrong by one: the one under
  `stopAfterStep5` has to stay, for the offline tests read the files after it. The card gives the count.
- A job is wrapped with two insertions, not one replacement: a route or another job inside a `go func` can be
  gated in the same pass, and `ApplyEdits` refuses edits that overlap.
- A gated file can't be scanned again in a unit test, since named jobs need types and the flags package
  isn't there. The test for a second run builds its candidate by hand.
- The functions with their files and signatures, and each unit test with its inputs.

Settled by the reviewing model in the spec (INT-098): in `propose`'s list a job started twice keeps its `#2`,
which is the id `apply --candidate` takes; a target has no type arguments; a file that doesn't type-check gives
only anonymous jobs. Not carried, only noted: `go (h)(1)` has the target `(h)`, as `ExprString` prints it; a
comment after a `go` statement on its line stands after the closing brace once the job is gated.

## D-077 S11b: apply gates jobs; the terminal look gets its signs (2026-12-31)

The check of S11b, from the export, the owner's chat copy, the harness log, the commits and probes of the
binary. The whole suite gives 54 of 56 here too, and only S12's two are left. S11b ran 108 minutes to step 9,
75 of them thinking, with 9 checkpoints, four budget cuts and no intervention; S11a took 96, 66, 8 and 5. It
took the card's four steps in order, a commit each, and every unit test passed the first time its code ran.
The card's names and numbers were right, and no existing test changed.

**What the probes found.** Jobs are gated as 6.5 says, and the output counts them as 7.1 does. The
reviewing model fixed two leftovers, as the owner asked (INT-100):

- A site gated for `one` and then for `two` was gated for `one` again by a third `apply`, and so on: only the
  outermost `Gate` of a route was looked at, since S7, and only the innermost `if` of a job, as the card
  said. 6.5 leaves alone a site that is wrapped for the key already, so both look through the other keys' now.
- When a file can't be written, the rollback failed on that same file and said `rollback failed`, though it
  was as it had been and everything else was back. A file that hasn't changed isn't written again.

**A test that couldn't fail.** `TestGateJobAgain` compared each changed text with the golden instead of with
the text before the call. Three of its five cases passed without the rule they were for, and two of them
didn't have the card's input either. Of 23 mutants of the session's code, seven survived its unit tests: those
three rules, three smaller ones, and a manifest that can't be written, which only a probe can show. The code
was right on all of them. The cases are the card's now, each compared with its own text, and four more were
added.

**Where the time went.** The first line of `src/` came after 11 minutes (30 in S11a), and nobody went over an
input twice: code blocks in the card do that much. Step 3 took 43 of the 108 minutes, through four checkpoints; after
each, the agent read the same three or four files again and drafted `gate_job.go` or its tests once more in
its reasoning, for its Next step still said "read `gate.go`, `adopt_context.go`, `gate_test.go` first". And
after step 9 was done and committed, a checkpoint came, and nine minutes went into whether the score row in
`docs/metrics/score.csv` may be committed: `AGENTS.md` says "commit both", the session file and `STATUS.md`.

**The one change for the next session** is in S20's card: "Done when" names the score row with the other
two. The settings, `AGENTS.md` and the harness stay as they are. INT-099's rule had nothing to do: the
harness logged no stretch that made nothing.

**The terminal look, the owner's idea (INT-101).** He ran `propose` on the shop fixture, found the list
"somewhat readable", and asked for signs like `:`, `-` and `->`, or icons, on top of S20's colour. Spec section 4
has them: `●` and `:` for a feature or a flag, `├─` and `└─` for what it holds, `→` before a place or a next
command, `-` between two facts, `✓` for what was done, `!` for what to look at. They are for a terminal only:
the scripts, and people's own, read the plain lines. No emoji, for they are two columns wide and change with
the font. One rule stands above a command's lines, with its name, instead of the parts `changes`, `checks` and
`done`: the signs do that work.

**S20's design was tried** in a scratch clone and thrown away. The card's first idea, a method of `style`
at each print, would have put the look into every function that makes a line. Every command makes plain lines
first, so one function from plain lines to the terminal's is enough, a table tests it whole, and off a
terminal it isn't called. 18 commands on each of two fixtures give the same bytes in a pipe as before, the
suite gives the same score, no existing test changes, and 19 of 20 mutants die in the card's tests (the last
has its line in the card now). `NO_COLOR` set to nothing doesn't count, as its convention has it.

**Open:** Ctrl-C during `apply` leaves the gated files behind, uncommitted, and the spec doesn't say what it
should do (Q40). It is older than this slice.
