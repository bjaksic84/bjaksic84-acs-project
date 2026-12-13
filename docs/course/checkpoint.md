# Checkpoint (Mon 14 Dec, 3-minute lightning talk, one slide)

The slide's content and what to say, as `pitch.md` did for the pitch. The slide itself is a Claude
Slides artifact; export it as PDF or PowerPoint and upload it. The written deliverable is
`sprint1.md`; the Moodle milestone is `milestone.md`. Every number is from the repository.

## The slide

**flagwire after Sprint 1: tier 1 done by a local 27B model**

- Big number: **31 / 31 tier 1 tests** (31 of 56 overall), with the score after each of the 20
  sessions as a step chart (0 on 30 Nov to 31 on 12 Dec).
- Cost line: 20 sessions, 30.5 h, 2.3M generated tokens at about 28 tok/s, 67 logged
  interventions, 89% of `src/` commits by the local model.
- **Finding: fit every step to the window** (about 34K tokens between checkpoints):
  1. **Settings:** 64K context, Q8_0 KV cache (no spill: 30 tok/s, not 20), effort low, 4K
     reasoning budget, Qwen sampling. Before: two S3 starts, six hours, no code.
  2. **Harness:** checkpoints from the agent's own Notes, stall and no-test alarms. Owner stepped
     in 12 times in the first 8 sessions, 4 times in the last 12.
  3. **Slice size:** 4 sessions sized by the feature took 51% of the time for 6 tests; 16 sized to
     one stretch made 25.

## What to say (about 3 minutes)

1. (20 s) Reminder: flagwire puts a Go app's routes and `FEATURE_X` switches behind OpenFeature
   flags, and only commits if the app still builds and its tests pass. The code is written by
   Qwen3.8 27B at 3 bits, on my 16 GB gaming GPU, through OpenCode; Opus wrote the spec and the
   locked tests first.
2. (25 s) Progress: Sprint 1's goal was tier 1, and it's done: 31 of 31 tests, from `init` and
   `scan` to `apply` with rollback, `adopt` and `status`. That took 20 sessions and 30 hours of
   the model's time. 89% of the commits to the code are the local model's; every other change is
   in the intervention log, 67 entries so far.
3. (40 s) The finding is about one number: about 34 thousand tokens. That's what the model has
   between two checkpoints in a 64K window. Everything that worked made each step fit in it. First
   the settings. With a 16-bit cache the model spilled out of the GPU and ran at 20 tokens a second;
   at Q8_0 it stays at 30. At the template's default effort it re-checked one sorting question six
   times in a ten-minute thought; two starts of one slice wrote no code in six hours. Effort low, a
   4K thinking budget and Qwen's own sampling fixed that.
4. (40 s) Second, the harness. OpenCode's summaries told the model to re-read the files, so it read
   and compacted and read again. My plugin builds each checkpoint from the agent's own notes
   instead, and flags a stretch that built nothing or ran no test. I stepped into sessions 12 times
   in the first eight, and 4 times in the last twelve.
5. (40 s) Third, slice size. `apply` as one card ran almost five hours, wrote a thousand-line file
   in one go and never built it. Split into seven cards, six took under an hour and a half each.
   Over the sprint, the four sessions sized by the feature took half the time and made 6 tests
   pass; the sixteen sized to fit made 25.
6. (15 s) Sprint 2: tier 2, 25 tests, starting with what the demo needs: the flag provider,
   flagd, deploy snippets and Glas, cut into cards of the same size. Thank you.
