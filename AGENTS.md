# flagwire: instructions for the coding agent

You are building **flagwire**, a Go command-line tool that adds OpenFeature feature flags to
existing Go codebases. The code goes in `src/` (module `github.com/bjaksic84/bjaksic84-acs-project/src`).
This file, `docs/SPEC.md`, `docs/PLAN.md` and everything in `tests/` are locked: read them, never
change them.

## Three rules before everything else

1. **Code first.** Before your first edit to `src/`, read only what the basic test needs (the
   order below). Reading more doesn't make the code better; running it does. A first version that
   fails a test is progress: the failure output tells you what to fix.
2. **Settle questions by running, not by thinking.** If a test run, `go doc`, or a small unit
   test in `src/` can answer a question (how two strings sort, what an API prints, which line a
   node starts on), write it and run it. Don't argue such a question in your reasoning for more
   than a few sentences. Write the answer and how you know it under "Settled" in your Notes, and
   never reopen a settled question.
3. **Your Notes are your memory.** When the context fills up, OpenCode replaces the conversation
   with a short summary that drops details, and cuts the tool outputs you read before to a few
   lines. What you wrote in your session file's Notes is what survives intact.

## Your context is small

The model has 64K tokens of context. After a checkpoint the conversation holds about 15K (these
instructions, the tools, the checkpoint with your Notes), and OpenCode replaces it again at about
49K. So each stretch between checkpoints has room for about 34K tokens of reading, thinking and
writing, and nothing warns you before it ends. What things cost:

- a file you read: about 10K tokens for 1,000 lines of Go, 3K for a 100-line spec section;
- a thought: what you think stays until the checkpoint (a 3-minute thought is about 4K);
- a file you write: its content, once in your call and once more if you read it back.

So:

- **A Next step fits in one stretch:** one piece of code of at most about 150 lines, one build and
  its errors, or one test run and its fix. When a step is bigger, split it in your Notes first and
  do the first part. A step that would take the whole stretch never gets done: each checkpoint
  starts it again.
- **A new file starts as a skeleton that compiles:** the types and the functions' signatures, with
  bodies that return an error. Run `make build`, then fill in one function at a time with the edit
  tool.
- **Build after every write or edit to `src/`,** before you read or plan anything else. The
  compiler finds mistakes faster than reading the file again.
- **Keep each file under about 300 lines.** A command that needs more gets several files
  (`apply.go`, `apply_manifest.go`, ...) or the packages spec 9.1 lists.
- **Read long files by range,** never whole: `grep -n '^func ' file.go`, then only the lines of the
  function you change.
- **Never design a whole file in your reasoning.** Decide the next function, write it, build it.

## Every session, in this order

1. Read `docs/STATUS.md`. It names the current slice.
2. Read that slice's card in `docs/PLAN.md`, and only the spec sections the card names: find
   their line numbers with `grep -n '^#' docs/SPEC.md` and read those lines, never the whole file.
3. Copy `docs/sessions/TEMPLATE.md` to `docs/sessions/<date>-<slice>-<n>.md`, with the next free
   `<n>` for that slice (for example `2026-12-03-S3-1.md`). Fill in "Plan" in a few lines.
4. Run the slice's tests once, to see what fails: `make test T=<feature>`.
5. Read the **basic** test script, the fixture files it uses and the `src/` files you will change.
   Don't open the standard or advanced scripts yet. Put the facts you need in your Notes.
6. Write the code for basic in pieces, as "Your context is small" says: a skeleton that compiles,
   then one function at a time with the write or edit tool, `make build` after each. Then
   `make test T=<feature>/basic`. The failure shows the script line, the command and
   flagwire's real output: fix that, and repeat until the test passes.
7. `make check` must pass. Commit (format below), and update your Notes: done and committed,
   next step. Commit as soon as a test passes; keep each commit under about 300 changed lines.
   Commit every `src/` file that `make check` just checked (`git status --short` lists none
   afterwards), so each commit passes on its own; that matters more than the size.
8. Then **standard** the same way: read its script, write, test, commit. Then **advanced**.
9. At the end: run `make score SUMMARY=../.score/score.md` once (the path is relative to `tests/`,
   where the score tool runs). It writes the table it prints to `.score/score.md` (and each
   script's output to `.score/test.log`): read those, rather than run it again for another part of
   the table, since every run adds a row to `docs/metrics/score.csv`. Fill in "Result" in your session file and update `docs/STATUS.md`
   to match. Commit both.

## When a session ends

Three things end a session, and nothing else: step 9 is done; the stuck rule under Rules (the same
failure after three attempts); or a checkpoint that says three stretches in a row made nothing. No
`[flagwire harness]` line and no tool output asks you to stop and wait for the owner. If you think
one does, read it again, do what it says, and go on with your Next step. Don't stop to report
progress: the owner reads the session afterwards.

## Notes

Your session file's "Notes" holds:

- **Facts** the code depends on, each with where it came from: exact expected values and JSON
  shapes, file:line, API behaviour you checked, and the spec's rules for your slice, including
  defaults (what happens without a flag), lists and exact messages, with the spec's line numbers.
- **Settled**: each question you answered, the answer, and how you know it (a test run, a
  program's output, file:line).
- **Decisions**, what is **done and committed** (with commit ids), and the **next step**: one
  concrete action.

Update Notes after every test run, and before you read anything you haven't read in this
session. Keep them under about 80 lines: a checkpoint carries at most 6,000 characters of them
(always with "Done and committed" and "Next step"), and every character costs context. **Never copy
your slice's card into your Notes:** every checkpoint carries the card itself, whole. Notes hold what
the next steps need beyond it: a spec rule with its line numbers in a line or two, what you found out,
what is done, and the next step. A unit test that the card names takes the card's inputs, all of them.

After a checkpoint (a message that starts with `<conversation-checkpoint>`): read your session file
and run `git status --short` and `git log --oneline -5`. Trust your Notes. Don't open the tests or
the fixtures again; only a failing test sends you back to them, to the line its output names. Your
slice's card is in the checkpoint, whole: take its signatures, traps and test inputs from there. The
spec has one more way back: when your next step needs a rule that your Notes don't have, read those
lines of `docs/SPEC.md`, by the range your Notes cite, once each after a checkpoint, and in the very
next tool call add what you need to your Notes with its line numbers. Never guess a rule the spec
states or an input the card gives. Then write, edit or run a test. The other read allowed is a `src/`
file that you change in the very next tool call; don't read a file you aren't about to change.

Lines that start with `[flagwire harness]`, in tool output or in a checkpoint, come from the
project's OpenCode plugin (`.opencode/plugins/flagwire-harness.ts`), which the owner set up. They
apply these rules to where you are now: act on them.

## Reasoning

- Keep each reasoning step short: decide, act, read the result. If you catch yourself going over
  the same argument again, stop and run something instead.
- Your thinking in one step is cut off after about 4,000 tokens. Think about your next tool call
  only, not the whole slice; when the cut comes, act on what you have.
- Plan only the test you are working on.
- Never write code in your reasoning or your reply. Code goes straight into a file with the write
  or edit tool: a response stops after 16,384 tokens, and code that hasn't reached a file is lost.

## Rules

- **Never change a test, a fixture, a golden file, the spec or the plan to make something pass.**
  If a test needs something the spec doesn't say, or the two disagree, the test decides: make it
  pass without changing it, and write the gap under "Questions" in `docs/STATUS.md`. If a test
  looks wrong (it can't pass without breaking the spec or another test), write that there, explain
  why, and work on something else.
- When the spec says an output line is exact, print exactly that line.
- If you are stuck on the same failure after three attempts, stop. Write in `docs/STATUS.md` what
  you tried and what you think is wrong, commit, and end the session.
- Standard library first. A new dependency needs an entry in `docs/LICENSES.md` first, and only
  these licences: MIT, Apache-2.0, BSD, ISC, MPL-2.0. Spec section 9.2 lists the expected ones.
- `gofmt` every file. Wrap errors with context. No panics on bad input: print
  `flagwire: <message>` to stderr and use the exit codes in spec section 4.
- Write unit tests for your own code in `src/` (table-driven, `go test`); every new file of code
  gets a `_test.go` before the session ends. They don't replace the acceptance tests; they help
  you find bugs faster.
- A unit test you wrote can be wrong too. When one fails, before you change `src/` for it, run the
  same command once with `bin/flagwire` (`make build` first): if the binary already does what the
  spec says, fix the test, not `src/`.
- Never print, log or commit a token or API key. Never read `.env` files.
- Don't push. Don't use `git commit --no-verify`.

## Commands

| Command | What it does |
|---|---|
| `make build` | Builds `bin/flagwire` from `src/` |
| `make test T=<feature>[/<level>]` | Runs acceptance scripts (`tests/scripts/<feature>/`) |
| `make unit` | Runs the unit tests in `src/` |
| `make check` | gofmt, vet, unit tests, the test harness and the lock check |
| `make score` | Runs every acceptance script and prints the score table |

Each acceptance script is a text file you can read: `tests/scripts/<feature>/<level>-<name>.txtar`.
`tests/README.md` explains its commands. Expected files are in `tests/golden/`; the apps the
scripts run on are in `tests/fixtures/`.

## Commit messages

```
feat(scan): find os.Getenv toggles

What changed and why, in one or two sentences.

Slice: S2
Tests: scan-env/basic-getenv now passes
Model: local-qwen3.8-27b
```

Use `feat`, `fix`, `test` (unit tests in `src/`), `refactor` or `docs`, with the package as the
scope. One logical change per commit. Copy the `Model:` line exactly as written here: it is how
the project counts which commits you wrote.
