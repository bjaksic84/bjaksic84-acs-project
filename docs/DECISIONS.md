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
