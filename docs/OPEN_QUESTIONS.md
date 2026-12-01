# Open questions

Unknowns to settle. Each says who can answer it and what it blocks. When one is answered, move it
to "Answered" with the date and where the answer is recorded.

## Open

**Q1. Docker Compose or Kubernetes for the flagd demo on Glas?** (owner) `deploy snippet` supports
both. Compose is simpler to show live; Kubernetes (k3d) shows the ConfigMap path. Blocks: S19 and
the demo script (UX tests U13 to U15).

**Q4. The GitHub OAuth app for the device flow.** (owner) `auth login github` needs an OAuth app
with device flow enabled; its client id goes in `DECISIONS.md` and becomes the default. Tests use
a fake GitHub, so this blocks only the real UX test (U11) and the demo.

**Q5. The digest of `ghcr.io/open-feature/flagd:v0.18.2`.** (anyone, from the registry) Glas pins
images by digest. Blocks: the Glas deploy (S19).

**Q10. Should the 8,192-token output cap change?** (owner and the reviewing model, after Q9) In S0
two responses, both long reasoning, stopped at 8,192 tokens (finish reason `length`), about 10
minutes of generation; OpenCode then went on with a synthetic message. A higher cap leaves room for
long plans, but OpenCode keeps room for the cap inside the 64K context, so compaction would likely
come earlier (it came at about 50K in S0). OpenCode sends `max_completion_tokens: 8192` with every
request (LM Studio log, S0; now in `docs/STACK.md`). Still to check: whether the owner's global
config (`limit.output`) or OpenCode's default sets it. In S1 one response was cut, at 10:49:43,
after 5 minutes of reasoning. Its reasoning stayed in the context, and the next step wrote `init.go`
with almost no new reasoning, so the cut cost little. The cap's largest cost so far is a background
summary in S0: at 17:31 one ran for 311 s, about 8K tokens, so it was most likely cut at the cap,
and it was written again at 17:37 (Q9). Nothing changes until S2 shows whether cut-offs recur.

**Q11. Why does shared GPU memory rise during a session?** (owner) In S0 and S1 it was 0.4 GB with
the model loaded and 1.2 GB during work, though `docs/STACK.md` recorded 0.2 GB at set-up, and the
routine asks for about 0.2. Generation speed falls in a straight line with context and shows no
break, so it isn't slowing the sessions yet. In S2 the owner notes roughly when it rises (soon
after the start, or as the context grows), and the review checks for a break in speed.

## Answered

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
