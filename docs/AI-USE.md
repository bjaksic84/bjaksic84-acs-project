# AI use, as it happens

The running record behind the report's AI-use declaration: every model, its exact pin, the date,
and what it produced. Add a row whenever a model does a new kind of work. Pins are in
`docs/STACK.md`; per-session detail is in `docs/sessions/`.

| Date | Model (pin) | Through | What it produced | What a person did with it |
|---|---|---|---|---|
| 2026-11-09 | Claude Opus 5.5 (`claude-opus-5-5`) | Claude Code (web) | Research on feature flag providers and harnesses; the plan; `docs/SPEC.md`; the test harness, fixtures, golden files and 59 acceptance scripts in `tests/`; `AGENTS.md`, `opencode.json`, the Makefiles, CI; these docs; drafts of the pitch and proposal | The owner set the direction and answered the design questions (language, harness, model host, demo app, logging rules), and reviews the pack |
| 2026-11-26 | Claude Opus 5.5 (`claude-opus-5-5`) | Claude Code (web) | The set-up guide; diagnosis of the OpenCode provider and GPU memory problems; the changes to `opencode.json` (D-014, D-015); the records in `STACK.md`, `DECISIONS.md` (D-013 to D-017) and `OPEN_QUESTIONS.md` | The owner ran every step on the PC and the Mac, measured speeds and memory, and chose the settings |
