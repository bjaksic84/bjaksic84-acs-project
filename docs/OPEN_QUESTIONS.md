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

**Q9. Why do some steps wait minutes for their first token?** (owner, from the LM Studio server
log) In S0, six steps waited 96 to 312 s, 19 of the session's 79 minutes, though each added only
0.5K to 3K tokens to the prompt; the median wait of the other steps was 3 s. The waits began at 16:42:39,
16:56:12, 17:16:02, 17:31:20, 17:37:04 and 17:54:44 on 2026-11-30 (local time). The session's token
totals are about 72K input and 12K generated tokens higher than its messages and compactions add
up to, so something outside the transcript used the model. One explanation fits the numbers:
OpenCode's own calls (a session title, summaries) go to the same model. They wait for the single
prediction slot, then replace the agent's ~40K-token prompt in LM Studio's cache, so the agent's
next step waits for that call and then processes its whole prompt again (one to two minutes).
Also seen: shared GPU memory rose from 0.4 to 1.2 GB during the session (baseline 0.2, D-016),
which could slow prompt processing; generation speed shows no break (it falls in a straight line
with context). Blocks nothing, but it is a quarter of the session's time. The LM Studio log kept
from S0 holds only the request at 17:54:21, a normal step (first token after 2 s), not the slow
one at 17:54:44. Verbose logging is now off; that is enough if the log still has a timestamped
line for each request. In S1 the owner notes what LM Studio shows during any wait over a minute
and keeps that part of the log, outside the repository.

**Q10. Should the 8,192-token output cap change?** (owner and the reviewing model, after Q9) In S0
two responses, both long reasoning, stopped at 8,192 tokens (finish reason `length`), about 10
minutes of generation; OpenCode then went on with a synthetic message. A higher cap leaves room
for long plans, but OpenCode keeps room for the cap inside the 64K context, so compaction would
likely come earlier (it came at about 50K in S0). OpenCode sends `max_completion_tokens: 8192` with
every request (LM Studio log, S0; now in `docs/STACK.md`). Still to check: whether the owner's
global config (`limit.output`) or OpenCode's default sets it. Nothing changes until S1 and S2
show whether cut-offs recur.

## Answered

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
(D-019).
