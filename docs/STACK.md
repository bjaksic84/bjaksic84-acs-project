# The agentic stack

Every tool and model used, pinned, with dates. When something changes, add a row with the date
instead of editing the old one: the sessions before and after are compared separately
(`docs/EXPERIMENT.md`). "TBD" fields are filled from the owner's setup (step 8) before the first
session.

## Coding agent (writes `src/`)

| Part | Pin | Since | Notes |
|---|---|---|---|
| Model | Qwen3.8 27B, GSQ RCO quantisation, IQ3_S GGUF (12.70 GB), from `ISTA-DASLab/Qwen3.8-27B-GSQ-RCO-GGUF` | 2026-11-26 | LM Studio model identifier: `qwen3.8-27b-gsq-rco`. LM Studio also loads the BF16 vision projector (`mmproj`) |
| Model server | LM Studio 0.4.29 (build 2), Vulkan llama.cpp runtime v2.83.0 | 2026-11-26 | Require Authentication on; Serve on Local Network off; server starts at login |
| Context length | 65536 tokens | 2026-11-26 | D-013 |
| KV cache | K and V quantised to Q8_0; offload KV cache to GPU memory on; unified KV cache on | 2026-11-26 | without it, 64K spilled 2 to 3 GB into shared memory (D-016) |
| Load settings | full GPU offload; max concurrent predictions 1; Flash Attention on | 2026-11-26 | checked at every load (the guide's part H) |
| GPU memory | with the model loaded: 15.0 of 16 GB dedicated, 0.2 GB shared; with nothing loaded and other apps closed: 0.7 GB dedicated, 0.1 GB shared | 2026-11-26 | other GPU apps on the PC stay closed during sessions |
| Sampling | LM Studio's defaults for the model | 2026-11-26 | record any change here. Reasoning is kept between turns (the chat template's default) |
| Generation speed | about 30 tok/s, on short prompts and on a 13K-token prompt (`docs/SPEC.md`), at 64K with the Q8_0 cache | 2026-11-26 | time to first token about 24 s for that 13K-token prompt, so about 540 tok/s of prompt processing. Before the Q8_0 cache: 20 tok/s on the long prompt (D-016) |
| Harness | OpenCode v2.4.1 | 2026-11-26 | `opencode.json` (locked) picks the model and sets the permissions; the provider is in the owner's global config (D-014, D-015) |
| Commit trailer | `Model: local-qwen3.8-27b` | | how commits by the agent are counted |
| Output cap | OpenCode sends `max_completion_tokens: 8192` with every request | 2026-11-26 | recorded 2026-11-30 from an S0 request in the LM Studio log; whether the owner's global config or OpenCode's default sets it is open (Q10) |
| Output cap | 16,384 tokens: `limit.output` for the model in the owner's global OpenCode config | 2026-12-01, from S3 | was 8,192 (row above); ten responses cut off in S0 to S2, and the compaction threshold doesn't move (D-024, INT-003) |
| Reasoning in requests | OpenCode sends the agent's earlier reasoning back as `reasoning_content` | 2026-11-26 | recorded 2026-11-30, same request; confirms the Sampling row. In S0, 69% of generated tokens were reasoning, the main reason the context filled to a compaction every 15 to 20 minutes |
| Agent tools | edit, write, read, glob, grep, shell, execute, question, skill, subagent, webfetch, websearch, generate_image, generate_video; `opencode.json` allows them all | 2026-11-26 | recorded 2026-11-30, same request. They stay allowed, and each use of the web, subagent, question and media tools is counted (D-020) |
| Compaction | OpenCode's defaults: automatic at 65,536 minus a 16K buffer (49,152 tokens); each summary written in the background from halfway to that threshold, then swapped in | 2026-11-26 | recorded 2026-12-01 from OpenCode's compaction docs and the S0 and S1 exports. The repository's `opencode.json` sets no `compaction`. With one prediction slot, the agent waits while a summary is written (Q9, D-021) |
| Reasoning effort | `xhigh`, the chat template's default: nothing in the recorded set-up sets `reasoning_effort`. At xhigh the template tells the model to "validate key assumptions, consider plausible alternatives" | 2026-11-26 to the discarded S3 attempt | recorded 2026-12-02 from Qwen3.8's chat template (D-026) |
| Reasoning effort | `low` | from S3-1 (restarted) | set by the owner in LM Studio (INT-008) and checked with "Checking the reasoning effort" below |
| Preserve thinking | the chat template's default, `true`: every earlier step's reasoning is in the prompt | 2026-11-26 | `false` keeps every step after the last user message, so it changes nothing within one prompt (Q12) |
| Sampling | temperature 0.1, top K 40, top P 0.95, min P 0.05, repeat penalty 1.1, presence penalty off: what "LM Studio's defaults" were for this model | 2026-11-26 to the first S3 attempt | recorded 2026-12-03 from the owner's Inference tab |
| Sampling | temperature 1.0, top K 20, top P 0.95, min P off, repeat penalty off, presence penalty off (Qwen's thinking-mode values) | from the second S3 start (2026-12-04) | INT-009. Ended the word-for-word loops (D-031) |
| Reasoning effort in requests | OpenCode stays on its default variant, which sends no effort. LM Studio accepts only `off` and `on` for this model through its API, so `low` in a request does nothing | 2026-12-04 | D-033; the effort comes from the template's default only |
| Reasoning budget | 4,096 tokens per response (Inference tab); budget message (Load tab): "Time is up. I'll act now with one tool call: write the code for the current test, or run the test." | from the third S3 start | D-032, INT-014; checked with "Checking the reasoning budget" below |
| Reasoning in requests | the harness drops reasoning from all but the last two steps before each request | from the third S3 start | D-032, Q12 |
| Harness plugin | `.opencode/plugins/flagwire-harness.ts` (locked): checkpoints made from the agent's Notes, reminders when `src/` hasn't changed for 20 minutes or the Notes for 15, reasoning dropped as above; log in `~/.cache/flagwire-harness.log` | from the third S3 start | D-027, D-032 |
| Compaction | background compaction off (`opencode.json`): the checkpoint is made at the threshold (49,152 tokens) | from the third S3 start | supersedes D-021 (D-032) |
| Reasoning in requests | every earlier step's reasoning is sent again (`STRIP_OLD_REASONING` off in the harness plugin); checkpoints, reminders and the reasoning budget stay | from S4 | in S3, dropping it changed an earlier message at every step and LM Studio processed the conversation again each time: 77 of 147 minutes of first-token waits (D-037, INT-020) |
| Harness plugin | as above, and: a checkpoint lists the session's commits and changes under `src/` that are newer than the Notes' "Next step" or not named in the session file, and asks for the Notes to be updated first; a reminder follows a commit under `src/` the session file doesn't name | from S5 | in S4 two checkpoints carried a Next step older than the code (D-038, INT-021) |
| Harness plugin | as above, and: only a session file git shows as new, changed or committed during the session counts as the session's; the reminders for a missing session file or empty Notes come 3 minutes after the start; a checkpoint allows one read of a spec section the Notes cite, for a rule they lack | from S6 | the first S5 start's checkpoint carried S4's Notes (D-040, INT-024); S2, S4 and S5 guessed spec facts lost at a compaction (D-041, INT-025) |
| Reasoning budget | 4,096 tokens per response, as before; budget message (Load tab): "Time is up. I'll act now with one tool call: the Notes edit that is due, if one is; else write the code for the current test, or run the test." | from S7 | D-046, INT-028: in S6 the old message displaced the Notes edit D-041 asks for after a spec read |
| Harness plugin | as above, and: a checkpoint says when the stretch before it changed nothing under `src/` and built or tested nothing (after three in a row: write Result and end the session); a reminder when changes under `src/` have waited 5 minutes for a build or test; Notes cut at 6,000 characters, always keeping "Done and committed" and "Next step"; session files of lettered slices (`S7a`) | from S7a | D-048, INT-032: S7-1 went round in circles for seven stretches, with a draft never built |
| Permissions | `opencode.json` asks for nothing: paths outside the repository denied except the temp folders and `/Users/*/go`; `rm -rf` denied except under the temp folders; `git push` and `git reset --hard` denied | from S7a | D-049, INT-033: S7-1 waited on a prompt while the owner was away |

## Machines and network

| Part | What | Notes |
|---|---|---|
| Model host | The owner's Windows gaming PC, AMD Radeon RX 7800 XT (16 GiB VRAM) | runs LM Studio only |
| Workstation | The owner's Mac (arm64) | runs OpenCode, Go, git and the tests |
| Link | Tailscale: `tailscale serve --bg 1234` on the PC, HTTPS inside the tailnet only | LM Studio listens on the PC's loopback only |
| Endpoint | `https://<pc-name>.<tailnet>.ts.net/v1` | in the owner's global OpenCode config, `~/.config/opencode/opencode.json`, as provider `lmstudio-pc`; kept out of the repository (D-015). `LM_BASE_URL` holds it for curl checks |
| Token | `LM_API_TOKEN`, an LM Studio API token named `flagwire-mac`, stored in Bitwarden and the Mac's Keychain, read by `~/.zshrc` | never committed or logged; the provider takes it through `env` |

## Checking the reasoning effort

On the Mac, with the model loaded. Run it twice per setting; at `low` the reasoning should be a small
fraction of what it is at `xhigh`:

```sh
curl -sS -H "Authorization: Bearer $LM_API_TOKEN" -H 'Content-Type: application/json' \
  "$LM_BASE_URL/chat/completions" -d '{"model": "qwen3.8-27b-gsq-rco", "max_tokens": 8192,
  "messages": [{"role": "user", "content": "A train leaves at 9:47 and arrives at 13:18. How long is the trip?"}]}' |
  python3 -c 'import json,sys; r=json.load(sys.stdin); m=r["choices"][0]["message"]; print(len(m.get("reasoning_content") or ""), "reasoning chars;", r["usage"])'
```

## Checking the reasoning budget

On the Mac, with the model loaded. First, which reasoning settings LM Studio accepts for the model
through its API (expected: `off` and `on`):

```sh
curl -sS -H "Authorization: Bearer $LM_API_TOKEN" "${LM_BASE_URL%/v1}/api/v1/models" |
  python3 -c 'import json,sys; [print(m.get("key") or m.get("id"), (m.get("capabilities") or {}).get("reasoning")) for m in json.load(sys.stdin).get("models", [])]'
```

Then set the reasoning budget to 64, run the curl under "Checking the reasoning effort" once, and
set it to 4096. At 64, `reasoning_tokens` should be about 64 plus the budget message, and the answer
should still come. If `reasoning_tokens` is in the hundreds, the budget isn't applied to API
requests.

To see which budget message is set, run this at 64 instead; it prints the end of the reasoning,
which should be the message:

```sh
curl -sS -H "Authorization: Bearer $LM_API_TOKEN" -H 'Content-Type: application/json' \
  "$LM_BASE_URL/chat/completions" -d '{"model": "qwen3.8-27b-gsq-rco", "max_tokens": 8192,
  "messages": [{"role": "user", "content": "A train leaves at 9:47 and arrives at 13:18. How long is the trip?"}]}' |
  python3 -c 'import json,sys; m=json.load(sys.stdin)["choices"][0]["message"]; print(repr((m.get("reasoning_content") or "")[-200:]))'
```

## Reviewing model (spec, tests, reviews; no `src/` except logged interventions)

| Part | Pin | Since | What it did |
|---|---|---|---|
| Model | Claude Opus 5.5 (`claude-opus-5-5`) | 2026-11-09 | the spec, the locked tests and fixtures, the plan, these docs |
| Model | Claude Opus 5.6 (`claude-opus-5-6`) | 2026-12-22, from S18's review | the reviews from S18 on, and the cards and spec changes that follow from them (D-070 to D-077); in `src/`, INT-087, INT-091, INT-096 and INT-100 |
| Harness | Claude Code (web), on the owner's subscription | 2026-11-09 | |

## Toolchain

| Tool | Pin | Notes |
|---|---|---|
| Go | 1.27.3 | CI pins it in `.github/workflows/ci.yml` |
| GitHub Actions | `actions/checkout` v7.0.1, `actions/setup-go` v7.0.0, by commit SHA | |
| Make | GNU Make 3.81 or newer | the Makefiles avoid newer features |

## Inside the product

| Part | Pin | Notes |
|---|---|---|
| OpenFeature Go SDK | v1.20.0 | added to the user's module by `apply` |
| OFREP provider | v0.1.7 | added by `provider add ofrep` |
| flagd | v0.18.2 | the flag server in the demo |
| Model for `propose` (tier 2) | the same local model, through any OpenAI-compatible endpoint | `FLAGWIRE_LLM_*` |

## Changes

| Date | What changed | Why |
|---|---|---|
| 2026-11-09 | First version | |
| 2026-11-26 | Model identifier, 64K context, measured speeds | Set-up, part B (D-013) |
| 2026-11-26 | Q8_0 KV cache, load settings, GPU memory | 64K spilled into shared memory (D-016) |
| 2026-11-26 | LM Studio and runtime versions, Flash Attention, OpenCode v2.4.1 | Set-up finished before S0 |
| 2026-11-30 | Output cap, reasoning in requests and agent tools recorded; nothing changed | Read from an S0 request in the LM Studio log (D-020, Q10) |
| 2026-12-01 | Output cap 8,192 → 16,384, from S3; `AGENTS.md` gains notes and compaction rules (not a pin, logged as INT-002) | S2's cut-off responses and loop (D-023, D-024) |
| 2026-12-02 | Reasoning effort xhigh → low, from the restarted S3 | A first S3 attempt wrote no code in about 3 hours (D-026, D-030, INT-008) |
| 2026-12-03 | Sampling to Qwen's thinking-mode values, from the second S3 start (recorded 2026-12-04) | Word-for-word loops at temperature 0.1 (INT-009) |
| 2026-12-04 | Reasoning budget 4,096; harness plugin with old reasoning dropped; background compaction off; OpenCode's variant stays default; from the third S3 start | The second S3 start wrote no code in about 3 hours (D-031 to D-033, INT-013, INT-014) |
| 2026-12-05 | The harness stops dropping old reasoning, from S4 | In S3 it broke LM Studio's prompt reuse at every step (D-037, INT-020) |
| 2026-12-06 | The harness says when git is ahead of the Notes' Next step, from S5 | In S4 two checkpoints carried a Next step older than the code (D-038, INT-021) |
| 2026-12-06 | The harness uses only the session's own session file and asks for Notes 3 minutes in; a checkpoint allows one read of a cited spec section; from S6 | The first S5 start's checkpoint carried S4's Notes; S5 guessed a spec rule its Notes had lost (D-040, D-041, INT-024, INT-025) |
| 2026-12-07 | The reasoning budget message names the Notes edit, from S7 | In S6 the old message displaced the Notes edit D-041 asks for after a spec read (D-046, INT-028) |
| 2026-12-07 | `AGENTS.md` says how small the context is; the harness acts on stretches that make nothing, unbuilt changes and long Notes; from S7a | S7-1 went round in circles on `apply` (D-047, D-048, INT-032) |
| 2026-12-07 | `opencode.json` asks for nothing, from S7a | S7-1 waited on a prompt while the owner was away (D-049, INT-033) |
