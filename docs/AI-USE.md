# AI use, as it happens

The running record behind the report's AI-use declaration: every model, its exact pin, the date,
and what it produced. Add a row whenever a model does a new kind of work. Pins are in
`docs/STACK.md`; per-session detail is in `docs/sessions/`.

| Date | Model (pin) | Through | What it produced | What a person did with it |
|---|---|---|---|---|
| 2026-11-09 | Claude Opus 5.5 (`claude-opus-5-5`) | Claude Code (web) | Research on feature flag providers and harnesses; the plan; `docs/SPEC.md`; the test harness, fixtures, golden files and 59 acceptance scripts in `tests/`; `AGENTS.md`, `opencode.json`, the Makefiles, CI; these docs; drafts of the pitch and proposal | The owner set the direction and answered the design questions (language, harness, model host, demo app, logging rules), and reviews the pack |
| 2026-11-26 | Claude Opus 5.5 (`claude-opus-5-5`) | Claude Code (web) | The set-up guide; diagnosis of the OpenCode provider and GPU memory problems; the changes to `opencode.json` (D-014, D-015); the records in `STACK.md`, `DECISIONS.md` (D-013 to D-017) and `OPEN_QUESTIONS.md` | The owner ran every step on the PC and the Mac, measured speeds and memory, and chose the settings |
| 2026-11-30 to 2026-12-12 | Qwen3.8 27B GSQ RCO IQ3_S (`qwen3.8-27b-gsq-rco`) | OpenCode v2.4.1, LM Studio 0.4.29 (`docs/STACK.md`) | Tier 1 in `src/`: 56 of the 63 commits that change it, trailer `Model: local-qwen3.8-27b`; its session files' Plan, Notes and Result | The owner started each session with the standard prompt, stepped in where `docs/INTERVENTIONS.md` says, and exported each session |
| 2026-11-30 to 2026-12-12 | Claude Opus 5.5 (`claude-opus-5-5`) | Claude Code (web) | The review of every session (Measurements, Verdict, `DECISIONS.md` D-018 to D-064); the changes to `AGENTS.md`, the harness plugin, the cards and the spec; six fixes in `src/` at the owner's request (INT-040, INT-045, INT-047, INT-049, INT-053, INT-059) | The owner chose every change and ran the sessions and the real `make check` and `make score` |
| 2026-12-13 | Claude Opus 5.5 (`claude-opus-5-5`) | Claude Code (web) | The Sprint 1 milestone, the checkpoint talk and its slide, the written sprint deliverable (`docs/course/`), the README's status, and tier 2's cards and schedule in `docs/PLAN.md` | The owner picked the finding and answered the planning questions |
| 2026-12-22 | Claude Opus 5.6 (`claude-opus-5-6`) | Claude Code (web) | The review of S18 (Measurements, Verdict, D-070), S19's card, two clarifications in the spec, and the scripts that run the whole suite at a review (`docs/review/modproxy.py`, `glasgo.sh`) | The owner ran the session and the real `make score-update`, and chose where the fix goes and Q35's answer |
