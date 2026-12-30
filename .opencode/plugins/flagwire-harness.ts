// flagwire harness: an OpenCode 2.4.1 plugin, loaded from .opencode/plugins/ (D-027).
// Locked (tests/LOCKED): it changes only as a logged intervention, and the agent can't edit it.
//
// It does three things and nothing else:
// 1. Checkpoints. When OpenCode compacts the conversation, the checkpoint is built from the agent's own
//    session file (Plan and Notes), the owner's messages and git, instead of a summary the model writes.
//    It also carries the slice's own card from docs/PLAN.md, whole, so that the Notes never copy it (D-073: in
//    S14 the agent spent about 30 minutes of thinking on shortening Notes that copied the card, 13 in S15,
//    where five tests lost inputs the card gave, D-072). It allows one read of the lines of the spec that the
//    Notes cite, for what they lack (D-041, Q14).
//    If the Notes are too thin to carry the work, or this session has no session file of its own yet (one
//    git shows as new, changed or committed since the session started: D-040), OpenCode writes its usual
//    summary. When src/ has changed since the Notes' "Next step" last changed, or a commit under src/ from
//    this session isn't named in the session file, the checkpoint lists those changes and says to update
//    the Notes first (D-038: in S4 two checkpoints carried a Next step written before the code it described).
//    A stretch between two checkpoints in which nothing under src/ changed and no build or test ran on code
//    that it hadn't run on yet has "made nothing": the checkpoint says that the Next step is done already or
//    too big, and what to do in each case; after STALL_LIMIT such stretches in a row, to write Result and end
//    the session (D-048: seven in a row in S7-1; D-076: in S11a two stretches read and tested the same again).
//    A stretch in which no test ran (make test, unit, check or score, go test) counts too: after
//    UNTESTED_LIMIT of them in a row the checkpoint says, in the owner's words, to write the current test's
//    code in the next call and run the test (D-062: in S9b small edits and builds kept the stall count at
//    zero for 43 minutes while nothing ran a test, until the owner wrote "WRITE CODE").
//    Notes over MAX_NOTES_CHARS are cut, keeping "Done and committed" and "Next step" (D-048).
// 2. Reminders. A short note, marked [flagwire harness], is added to the latest tool result when nothing
//    under src/ has changed for CODE_MINUTES, the session file hasn't changed for NOTES_MINUTES, or a
//    commit under src/ from this session isn't named in the session file yet (AGENTS.md step 7; the note
//    ends "then go on with that Next step", since S10-1's agent read it as an order to stop: D-063); and from
//    START_MINUTES into the session while it has no session file, or one without Notes (D-040). Also when
//    src/ has changes that nothing built or tested for BUILD_MINUTES, and when the Notes are longer than a
//    checkpoint carries (D-048: S7-1 wrote 984 lines and built them two hours later, when the owner said so).
// 3. STRIP_OLD_REASONING drops the agent's reasoning from all but the last KEEP_REASONING steps before
//    each request (Q12). On from the third start of S3 (D-032); off from S4 (D-037): changing earlier
//    messages at every step made LM Studio process the whole conversation again for each request.
// Each action is logged to ~/.cache/flagwire-harness.log for the session review.
// Smoke test: create ~/.config/opencode/flagwire-harness-test to set every threshold to 0.

import { Plugin } from "@opencode/plugin"
import { execFileSync } from "node:child_process"
import { appendFileSync, existsSync, mkdirSync, readFileSync, readdirSync, statSync } from "node:fs"
import os from "node:os"
import path from "node:path"

const TAG = "[flagwire harness]"
// startMinutes: from the session's start, a session file with Notes is due (D-040: S4's and the first S5
// start's first compactions came 9 and 6 minutes in, before any Notes, and fell back to OpenCode's summary).
// buildMinutes: changes under src/ that no build or test has seen yet (D-048).
const LIMITS = { codeMinutes: 20, notesMinutes: 15, startMinutes: 3, minNoteLines: 3, buildMinutes: 5 }
const TEST_LIMITS = { codeMinutes: 0, notesMinutes: 0, startMinutes: 0, minNoteLines: 0, buildMinutes: 0 }
const MAX_NOTES_CHARS = 6_000
// A card longer than this is cut, with its lines to read (S14's, the longest, is 9,005).
const MAX_CARD_CHARS = 10_000
const STALL_LIMIT = 3
const UNTESTED_LIMIT = 2
// A shell (or execute) call that builds or tests the code.
const BUILD_OR_TEST = /\bmake\s+(build|test|check|unit)\b|\bgo\s+(build|test|vet)\b/
// A shell (or execute) call that runs tests.
const TEST_RUN = /\bmake\s+(test|check|unit|score)\b|\bgo\s+test\b/
const STRIP_OLD_REASONING = false
const KEEP_REASONING = 2
const OWNER_HEADING = "## The owner's messages (verbatim)"
const SESSION_FILE = /^\d{4}-\d{2}-\d{2}-(S\d+[a-z]?)-\d+\.md$/
const TEST_FLAG = path.join(os.homedir(), ".config", "opencode", "flagwire-harness-test")
const LOG = path.join(os.homedir(), ".cache", "flagwire-harness.log")

type Part = { type?: string; [key: string]: any }
type Msg = { role: string; content: any; metadata?: Record<string, unknown>; [key: string]: any }

// When the plugin first saw each OpenCode session.
const started = new Map<string, number>()
// The most steps whose reasoning was dropped in one request, per session: logged when it grows.
const stripped = new Map<string, number>()
// The Notes' "Next step" as last seen, per session, and when it last changed.
const nextSteps = new Map<string, { text: string; changed: number }>()
// When the agent last built or tested the code, and when it last ran a test, per session.
const runs = new Map<string, number>()
const tests = new Map<string, number>()
// When a build or a test last ran on code that it hadn't run on yet, per session (D-076).
const freshRuns = new Map<string, number>()
// When the last checkpoint was made, and how many stretches in a row before it made nothing, per session.
const checkpoints = new Map<string, number>()
const stalls = new Map<string, number>()
// How many stretches in a row before the last checkpoint ran no test, per session.
const untestedRuns = new Map<string, number>()

function limits() {
  return existsSync(TEST_FLAG) ? TEST_LIMITS : LIMITS
}

function log(line: string) {
  try {
    mkdirSync(path.dirname(LOG), { recursive: true })
    appendFileSync(LOG, `${new Date().toISOString()} ${line}\n`)
  } catch {}
}

function git(root: string, args: string[]): string {
  try {
    return execFileSync("git", ["-C", root, ...args], {
      encoding: "utf8",
      timeout: 5000,
      stdio: ["ignore", "pipe", "ignore"],
    }).trimEnd() // not trim(): git status --porcelain lines can start with a space
  } catch {
    return ""
  }
}

function minutes(ms: number) {
  return Math.max(0, Math.floor(ms / 60_000))
}

// The lines under a "## " heading that starts with `heading`, up to the next "## " heading.
function section(text: string, heading: string): string {
  const lines = text.split("\n")
  const start = lines.findIndex((line) => line.startsWith(heading))
  if (start < 0) return ""
  let end = lines.length
  for (let i = start + 1; i < lines.length; i++) {
    if (lines[i].startsWith("## ")) {
      end = i
      break
    }
  }
  return lines.slice(start + 1, end).join("\n").trim()
}

// Lines the agent wrote, leaving out the template's own prompts ("- Decisions:") and blank lines.
function substantive(text: string): number {
  return text
    .split("\n")
    .map((line) => line.trim())
    .filter((line) => line !== "")
    .filter((line) => !/^[-*]\s*[^:]{1,80}:$/.test(line))
    .filter((line) => !line.startsWith("Your memory")).length
}

// Whether git shows a file as this session's work: new or changed in the work tree, or committed since
// the session started. A file that a pull rewrote just before the session is none of these (D-040).
function ownedBySession(root: string, rel: string, since: number): boolean {
  if (git(root, ["status", "--porcelain=v1", "--untracked-files=all", "--", rel]) !== "") return true
  const committed = Number(git(root, ["log", "-1", "--format=%ct", "--", rel]))
  return Number.isFinite(committed) && committed > 0 && committed * 1000 >= since - 2_000
}

// The session file this OpenCode session writes: the newest one changed since the session started that
// git shows as this session's work.
function sessionFile(root: string, since: number): string | undefined {
  const dir = path.join(root, "docs", "sessions")
  let names: string[] = []
  try {
    names = readdirSync(dir).filter((name) => SESSION_FILE.test(name))
  } catch {
    return undefined
  }
  const fresh = names
    .map((name) => ({ name, time: statSync(path.join(dir, name)).mtimeMs }))
    .filter((file) => file.time >= since - 60_000)
    .filter((file) => ownedBySession(root, path.join("docs", "sessions", file.name), since))
    .sort((a, b) => b.time - a.time)[0]
  return fresh ? path.join(dir, fresh.name) : undefined
}

// The latest change under src/: the last commit that touched it, or a changed file not yet committed.
function lastSrcChange(root: string): number {
  let time = 0
  const committed = Number(git(root, ["log", "-1", "--format=%ct", "--", "src"]))
  if (Number.isFinite(committed)) time = committed * 1000
  for (const line of git(root, ["status", "--porcelain=v1", "--untracked-files=all", "--", "src"]).split("\n")) {
    let file = line.slice(3).trim()
    if (!file) continue
    if (file.includes(" -> ")) file = file.split(" -> ")[1]
    try {
      time = Math.max(time, statSync(path.join(root, file)).mtimeMs)
    } catch {}
  }
  return time
}

// Whether line starts one of the Notes' items named by words (a regex alternation): a "### Next step"
// heading, a "- Next step:" bullet, a plain "Next step:" line at column 0 that ends in a colon, the
// way S7a's and S7b's agents wrote them (the plain form wasn't recognised before, D-051), or a plain
// "Next step: <text>" line at column 0 with the item's text after the colon, the way S9a's agent wrote
// it (D-061).
function itemStart(line: string, words: string): boolean {
  return (
    new RegExp(`^\\s*(#{2,4}\\s*|[-*]\\s*)(\\*\\*)?(${words})\\b`, "i").test(line) ||
    new RegExp(`^(\\*\\*)?(${words})\\b.*:(\\*\\*)?\\s*$`, "i").test(line) ||
    new RegExp(`^(\\*\\*)?(${words})(\\*\\*)?\\s*:`, "i").test(line)
  )
}

// The part of the Notes that the item named by words starts, up to the next heading or the next of
// the template's own items.
function noteItem(notes: string, words: string, others: string): string {
  const lines = notes.split("\n")
  const start = lines.findIndex((line) => itemStart(line, words))
  if (start < 0) return ""
  const out = [lines[start]]
  for (const line of lines.slice(start + 1)) {
    if (/^#{2,4}\s/.test(line) || itemStart(line, others)) break
    out.push(line)
  }
  return out.join("\n").trim()
}

// The "Next step" part of the Notes. Only compared with itself, never parsed.
function nextStep(notes: string): string {
  return noteItem(notes, "next step", "facts|settled|decisions|done and committed")
}

// The "Done and committed" part of the Notes, found the way nextStep finds its part.
function doneItem(notes: string): string {
  return noteItem(notes, "done and committed", "facts|settled|decisions|next step")
}

// Notes as a checkpoint carries them: at most MAX_NOTES_CHARS, and "Done and committed" and "Next step"
// always, after the cut if the cut would drop them (S7-1's last checkpoint lost both).
function cutNotes(notes: string): string {
  if (notes.length <= MAX_NOTES_CHARS) return notes
  const parts = [doneItem(notes), nextStep(notes)].filter((text) => text !== "")
  let room = MAX_NOTES_CHARS
  for (let i = 0; i < 3; i++) {
    const kept = parts.filter((text) => notes.indexOf(text) + text.length > room)
    const next = Math.max(0, MAX_NOTES_CHARS - kept.join("\n").length)
    if (next === room) break
    room = next
  }
  const kept = parts.filter((text) => notes.indexOf(text) + text.length > room)
  return [
    notes.slice(0, room).trimEnd(),
    `(Notes cut here at ${MAX_NOTES_CHARS.toLocaleString("en")} characters: keep them shorter.` +
      (kept.length > 0 ? " Your 'Done and committed' and 'Next step' follow.)" : ")"),
    ...kept,
  ].join("\n")
}

// The slice's card, as docs/PLAN.md has it: from its "### <slice> " heading to the next heading, with a
// heading of its own that names its lines. The slice is in the session file's name. Empty when there is none.
function sliceCard(root: string, file: string): string[] {
  const slice = path.basename(file).match(SESSION_FILE)?.[1]
  if (!slice) return []
  let lines: string[] = []
  try {
    lines = readFileSync(path.join(root, "docs", "PLAN.md"), "utf8").split("\n")
  } catch {
    return []
  }
  const start = lines.findIndex((line) => line.startsWith(`### ${slice} `))
  if (start < 0) return []
  let end = start + 1
  while (end < lines.length && !/^#{2,3}\s/.test(lines[end])) end++
  while (end > start + 1 && lines[end - 1].trim() === "") end--
  const card = lines.slice(start, end).join("\n")
  const where = `docs/PLAN.md ${start + 1}-${end}`
  return [
    "",
    `## Your slice's card (${where}, copied whole at every checkpoint: never copy it into your Notes)`,
    card.length <= MAX_CARD_CHARS
      ? card
      : `${card.slice(0, MAX_CARD_CHARS).trimEnd()}\n(The card is cut here: read the rest in ${where}.)`,
  ]
}

// Whether the request comes right after a tool call that built or tested the code.
function justBuilt(messages: Msg[]): boolean {
  return justRan(messages, BUILD_OR_TEST)
}

// Whether the request comes right after a shell (or execute) call whose text matches pattern. Notes that
// name a command (an edit) don't run it (D-076).
function justRan(messages: Msg[], pattern: RegExp): boolean {
  if (messages[messages.length - 1]?.role !== "tool") return false
  for (let i = messages.length - 2; i >= 0; i--) {
    const message = messages[i]
    if (message.role !== "assistant") continue
    if (!Array.isArray(message.content)) return false
    return message.content.some(
      (part: Part) =>
        part?.type === "tool-call" &&
        (part.name === undefined || part.name === "shell" || part.name === "execute") &&
        pattern.test(JSON.stringify(part)),
    )
  }
  return false
}

type Commit = { hash: string; time: number; subject: string }

// Commits that touched src/ since the session started, newest first. time is in milliseconds.
function sessionCommits(root: string, start: number): Commit[] {
  const out: Commit[] = []
  for (const line of git(root, ["log", "-30", "--abbrev=7", "--format=%h%x09%ct%x09%s", "--", "src"]).split("\n")) {
    const [hash, seconds, ...subject] = line.split("\t")
    const time = Number(seconds) * 1000
    if (!hash || !Number.isFinite(time) || time < start - 2_000) continue // %ct is whole seconds
    out.push({ hash, time, subject: subject.join("\t") })
  }
  return out
}

// Uncommitted changes under src/, as git status prints them, with each file's last change.
function srcChanges(root: string): { line: string; time: number }[] {
  const out: { line: string; time: number }[] = []
  for (const line of git(root, ["status", "--porcelain=v1", "--untracked-files=all", "--", "src"]).split("\n")) {
    let file = line.slice(3).trim()
    if (!file) continue
    if (file.includes(" -> ")) file = file.split(" -> ")[1]
    let time = Date.now()
    try {
      time = statSync(path.join(root, file)).mtimeMs
    } catch {}
    out.push({ line: line.trimEnd(), time })
  }
  return out
}

// Commits from this session under src/ that the session file doesn't name by id.
function unrecorded(commits: Commit[], file: string): Commit[] {
  const text = readFileSync(file, "utf8")
  return commits.filter((commit) => !text.includes(commit.hash.slice(0, 7)))
}

// Where git has moved on from the Notes: commits the session file doesn't name, and changes under src/
// since "Next step" last changed. Empty when the Notes are current.
function gitAhead(root: string, file: string, start: number, since: number | undefined, now: number): string[] {
  const all = sessionCommits(root, start)
  const missing = new Set(unrecorded(all, file).map((commit) => commit.hash))
  const commits = all.filter((commit) => missing.has(commit.hash) || (since !== undefined && commit.time > since))
  const changed = since === undefined ? [] : srcChanges(root).filter((change) => change.time > since)
  if (commits.length === 0 && changed.length === 0) return []
  const out = [
    "## Git is ahead of your Next step",
    `${TAG} ` +
      (since === undefined
        ? "Your Notes don't name every commit you made under src/ in this session"
        : `Your Next step hasn't changed for ${minutes(now - since)} minutes, and src/ has changed since then`) +
      ", so part of it may be done already. Check it against the lists below (git diff for the files), then " +
      "update 'Done and committed' and 'Next step' in your Notes before you act on it.",
  ]
  if (commits.length > 0) {
    out.push("Commits under src/ in this session that your Notes don't name, or that came after your Next step:")
    out.push(...commits.map((commit) => `${commit.hash} ${commit.subject}`))
  }
  if (changed.length > 0) {
    out.push("Not committed, changed after your Next step:")
    out.push(...changed.map((change) => change.line))
  }
  return out
}

function textOf(message: Msg): string {
  if (typeof message.content === "string") return message.content
  if (!Array.isArray(message.content)) return ""
  return message.content
    .filter((part: Part) => part?.type === "text")
    .map((part: Part) => String(part.text ?? ""))
    .join("\n")
}

// The owner's messages kept in an earlier checkpoint: our own list, and "[User]:" entries in its recent context.
function fromCheckpoint(text: string): string[] {
  const out: string[] = []
  for (const line of section(text, OWNER_HEADING).split("\n")) {
    const match = line.match(/^- (.+)$/)
    if (match) out.push(match[1])
  }
  const recent = text.match(/<recent-context>([\s\S]*?)<\/recent-context>/)
  if (recent) {
    let current: string | undefined
    for (const line of recent[1].split("\n")) {
      if (line.startsWith("[User]: ")) {
        if (current !== undefined) out.push(current)
        current = line.slice("[User]: ".length)
      } else if (/^\[(Assistant|Tool|Shell|Synthetic|Skill|Attached)/.test(line)) {
        if (current !== undefined) out.push(current)
        current = undefined
      } else if (current !== undefined) {
        current += "\n" + line
      }
    }
    if (current !== undefined) out.push(current)
  }
  return out
}

// Everything the owner typed into this session, oldest first, each once.
function ownerMessages(messages: Msg[]): string[] {
  const out: string[] = []
  for (const message of messages) {
    if (message.role !== "user") continue
    const text = textOf(message).trim()
    if (!text) continue
    if (text.startsWith("<conversation-checkpoint>")) out.push(...fromCheckpoint(text))
    else if (!text.startsWith("The following shell command was executed by the user")) out.push(text)
  }
  const seen = new Set<string>()
  return out
    .map((text) => text.replace(/\s*\n\s*/g, " ").trim())
    .filter((text) => text !== "" && !seen.has(text) && seen.add(text))
}

function checkpoint(
  root: string,
  file: string,
  owner: string[],
  ahead: string[],
  stalled: number,
  untested: number,
): string | undefined {
  const text = readFileSync(file, "utf8")
  const plan = section(text, "## Plan")
  const full = section(text, "## Notes")
  if (substantive(full) < limits().minNoteLines) return undefined
  const notes = cutNotes(full)
  const card = sliceCard(root, file)
  const rel = path.relative(root, file)
  const write = stalled < STALL_LIMIT && untested >= UNTESTED_LIMIT
  const next =
    stalled >= STALL_LIMIT || write
      ? "Read the last part below first and do what it says."
      : stalled > 0
        ? "Your last stretch made nothing (the last part below): bring your Next step up to date first, then " +
          "write or edit code."
        : ahead.length === 0
          ? "Continue from the next step in your Notes: write, edit or run a test."
          : "Git is ahead of your Next step (the last part below): bring 'Done and committed' and 'Next step' up " +
            "to date from it first, then write, edit or run a test."
  const stall =
    stalled === 0
      ? []
      : [
          "",
          "## The last stretch made nothing",
          stalled < STALL_LIMIT
            ? `${TAG} Since the last checkpoint nothing under src/ changed, and no build or test ran on code that it ` +
              `hadn't run on before (${stalled === 1 ? "one such stretch" : `${stalled} such stretches in a row`}). ` +
              "If your Next step is something you have read or run already, it is done: don't do it again, and " +
              "write in its place the next piece of code to write. If it is too big for one stretch (AGENTS.md, " +
              '"Your context is small"), rewrite it in your Notes as smaller steps. Then do the first one now, at ' +
              "most about 150 lines with the write or edit tool, then make build."
            : `${TAG} ${stalled} stretches in a row made nothing: nothing under src/ changed, and no build or test ` +
              "ran on code that it hadn't run on before. Stop working on the slice. Fill in 'Result' in your " +
              "session file with where you are and what blocks you, update docs/STATUS.md to match, commit both, " +
              "and end the session.",
        ]
  const untestedPart = !write
    ? []
    : [
        "",
        "## No test ran",
        `${TAG} ${untested} stretches in a row ran no test (make test, make unit, go test). The owner's words: ` +
          "\"Do NOT waste time reading, your long thinking processes take tokens themselves along with your reading " +
          "you wont get any work done, respect what the harness instructs and start writing CODE, if it breaks the " +
          "tests will indicate and you will fix accordingly, do NOT be afraid of broken code.\" In your next call, " +
          "write the code for the current test with the write or edit tool, with what your Notes already say; then " +
          "make build and run that test, and fix what its output names.",
      ]
  return [
    "## How this checkpoint was made",
    `${TAG} The conversation before this point was replaced by your own session file, ${rel}, copied just now, ` +
      "and the repository state from git. Your Notes are your memory: trust them. Don't open the tests or the " +
      "fixtures again unless a failing test's output names a line. " +
      (card.length > 0
        ? "Your slice's card is below, whole: take its signatures, its traps and its tests' inputs from there. "
        : "") +
      "If your next step needs a spec rule that your " +
      "Notes don't have, read those lines of docs/SPEC.md, the ones your Notes cite, once, and add what you need " +
      `to your Notes in the next call; never guess it (Q14). ${next} The other read allowed is a src/ file that ` +
      "you change in the very next tool call.",
    "",
    OWNER_HEADING,
    ...(owner.length > 0 ? owner.map((message) => `- ${message}`) : ["(none)"]),
    "",
    `## Your Plan (${rel})`,
    plan || "(empty)",
    "",
    `## Your Notes (${rel})`,
    notes,
    ...card,
    "",
    "## Git, just now",
    "$ git log --oneline -5",
    git(root, ["log", "--oneline", "-5"]) || "(no commits)",
    "$ git status --short",
    git(root, ["status", "--short"]) || "(clean)",
    ...(ahead.length > 0 ? ["", ...ahead] : []),
    ...stall,
    ...untestedPart,
  ].join("\n")
}

// Adds `note` to the latest tool result. Returns false when the request doesn't end with one.
function appendToToolResult(messages: Msg[], note: string): boolean {
  const index = messages.length - 1
  const message = messages[index]
  if (!message || message.role !== "tool" || !Array.isArray(message.content)) return false
  const parts = [...message.content]
  const last = parts.length - 1
  const part = parts[last]
  if (!part || part.type !== "tool-result" || !part.result) return false
  const value = part.result.value
  let result
  if (part.result.type === "text") {
    result = { type: "text", value: `${typeof value === "string" ? value : JSON.stringify(value)}\n\n${note}` }
  } else if (part.result.type === "json") {
    result = { type: "text", value: `${JSON.stringify(value)}\n\n${note}` }
  } else if (part.result.type === "content" && Array.isArray(value)) {
    result = { type: "content", value: [...value, { type: "text", text: note }] }
  } else {
    return false
  }
  parts[last] = { ...part, result }
  // OpenCode rebuilds a message that carries metadata into its own message type before sending it.
  messages[index] = { ...message, content: parts, metadata: { ...(message.metadata ?? {}), flagwire: "reminder" } }
  return true
}

// Drops reasoning from all but the last KEEP_REASONING assistant messages. Returns how many lost it.
function stripOldReasoning(messages: Msg[]): number {
  let count = 0
  const assistants = messages.flatMap((message, index) => (message.role === "assistant" ? [index] : []))
  for (const index of assistants.slice(0, Math.max(0, assistants.length - KEEP_REASONING))) {
    const message = messages[index]
    if (!Array.isArray(message.content)) continue
    const kept = message.content.filter((part: Part) => part?.type !== "reasoning")
    if (kept.length === message.content.length || kept.length === 0) continue
    messages[index] = { ...message, content: kept, metadata: { ...(message.metadata ?? {}), flagwire: "reasoning" } }
    count++
  }
  return count
}

// Records when the Notes' "Next step" last changed. The first time it is seen, the file's own time stands in.
function trackNextStep(id: string, root: string, start: number, now: number) {
  const file = sessionFile(root, start)
  if (!file) return
  const text = nextStep(section(readFileSync(file, "utf8"), "## Notes"))
  const seen = nextSteps.get(id)
  if (seen === undefined) nextSteps.set(id, { text, changed: Math.min(now, statSync(file).mtimeMs) })
  else if (seen.text !== text) nextSteps.set(id, { text, changed: now })
}

// The reminders due now, if any.
function reminders(root: string, start: number, now: number, lastRun: number | undefined): string[] {
  const limit = limits()
  const out: string[] = []
  const file = sessionFile(root, start)
  const done = file ? substantive(section(readFileSync(file, "utf8"), "## Result")) > 0 : false
  const unbuilt = srcChanges(root).filter((change) => change.time > Math.max(start, lastRun ?? 0))
  if (!done && unbuilt.length > 0) {
    const waiting = minutes(now - Math.min(...unbuilt.map((change) => change.time)))
    if (waiting >= limit.buildMinutes) {
      const files = unbuilt.map((change) => change.line.slice(3).trim())
      out.push(
        `${TAG} ${files.slice(0, 3).join(", ")}${files.length > 3 ? ` and ${files.length - 3} more` : ""} changed ` +
          `${waiting} minutes ago, and nothing has built or tested ${files.length === 1 ? "it" : "them"} since. ` +
          "Run make build now, then the test, " +
          "and fix what they report before you write or read anything else.",
      )
    }
  }
  const codeIdle = minutes(now - Math.max(start, lastSrcChange(root)))
  if (!done && codeIdle >= limit.codeMinutes) {
    out.push(
      `${TAG} ${codeIdle} minutes without a change under src/. Stop reading and planning. Write the code for the ` +
        "current test now with the write or edit tool, then make build and run the test: its failure output tells " +
        "you what is missing.",
    )
  }
  const checkpointNote =
    "The first checkpoint comes at about 50K of context, often 6 to 12 minutes in, and is built from these " +
    "Notes; without them OpenCode writes its own summary and you lose what you read."
  if (!file) {
    if (minutes(now - start) >= limit.startMinutes) {
      out.push(
        `${TAG} You have no session file yet. Before you read anything else, copy docs/sessions/TEMPLATE.md to ` +
          "docs/sessions/<date>-<slice>-<n>.md, fill in Plan, and put the facts you have so far in its Notes " +
          `(AGENTS.md step 3). ${checkpointNote}`,
      )
    }
  } else {
    const notes = section(readFileSync(file, "utf8"), "## Notes")
    if (substantive(notes) < LIMITS.minNoteLines && minutes(now - start) >= limit.startMinutes) {
      out.push(
        `${TAG} ${path.relative(root, file)} has no Notes yet. Before you read anything else, fill in Plan and put ` +
          `the facts you have so far in its Notes, each with where it came from. ${checkpointNote}`,
      )
    }
    const missing = unrecorded(sessionCommits(root, start), file)
    if (missing.length > 0) {
      out.push(
        `${TAG} Your Notes don't name ${missing.map((commit) => commit.hash).join(", ")} yet. Before the next ` +
          "command, add each under 'Done and committed' with its id, and rewrite 'Next step' (AGENTS.md step 7); " +
          "then go on with that Next step. This note doesn't end the session (AGENTS.md, \"When a session ends\").",
      )
    }
    if (notes.length > MAX_NOTES_CHARS) {
      out.push(
        `${TAG} Your Notes are ${notes.length.toLocaleString("en")} characters; a checkpoint carries ` +
          `${MAX_NOTES_CHARS.toLocaleString("en")} (and always 'Done and committed' and 'Next step'). Shorten them ` +
          "in your next call: drop what is done, what is already in the code, and all that your slice's card " +
          "says, since every checkpoint carries the card itself.",
      )
    }
    const notesIdle = minutes(now - Math.max(start, statSync(file).mtimeMs))
    if (notesIdle >= limit.notesMinutes) {
      out.push(
        `${TAG} ${path.relative(root, file)} hasn't changed for ${notesIdle} minutes. Before you read anything ` +
          "else, add to its Notes what you have learned since: facts with their source, settled questions with " +
          "their answers, decisions, and the next step. When the context fills up, the conversation is replaced " +
          "by those Notes.",
      )
    }
  }
  return out
}

export default Plugin.define({
  id: "flagwire.harness",
  async setup(ctx: any) {
    const base: string = ctx.location?.directory ?? process.cwd()
    const root = git(base, ["rev-parse", "--show-toplevel"]) || base
    if (!existsSync(path.join(root, "docs", "sessions", "TEMPLATE.md"))) return
    log(`loaded in ${root}${existsSync(TEST_FLAG) ? " (test thresholds)" : ""}`)

    await ctx.session.hook("context", async (event: any) => {
      try {
        const id = String(event.sessionID)
        const now = Date.now()
        if (!started.has(id)) started.set(id, now)
        if (STRIP_OLD_REASONING) {
          const count = stripOldReasoning(event.messages)
          if (count > (stripped.get(id) ?? 0)) {
            stripped.set(id, count)
            log(`${id} reasoning dropped from ${count} earlier steps`)
          }
        }
        trackNextStep(id, root, started.get(id)!, now)
        const built = justBuilt(event.messages)
        const tested = justRan(event.messages, TEST_RUN)
        if (built || tested) {
          const changed = lastSrcChange(root)
          if ((built && changed > (runs.get(id) ?? 0)) || (tested && changed > (tests.get(id) ?? 0)))
            freshRuns.set(id, now)
        }
        if (built) runs.set(id, now)
        if (tested) tests.set(id, now)
        const due = reminders(root, started.get(id)!, now, runs.get(id))
        if (due.length > 0 && appendToToolResult(event.messages, due.join("\n\n"))) {
          log(`${id} reminder: ${due.map((text) => text.slice(TAG.length + 1, TAG.length + 40)).join(" | ")}`)
        }
      } catch (error) {
        log(`context hook error: ${error}`)
      }
    })

    await ctx.session.hook("compaction", async (event: any) => {
      try {
        const id = String(event.sessionID)
        const now = Date.now()
        const start = started.get(id) ?? now
        const file = sessionFile(root, start)
        // A stretch made something if, since the last checkpoint, src/ changed or a build or a test ran on code
        // that it hadn't run on yet. The same test on the same code tells the agent nothing new (D-076).
        const previous = checkpoints.get(id)
        const made =
          previous === undefined || lastSrcChange(root) > previous || (freshRuns.get(id) ?? 0) > previous
        const finished = file ? substantive(section(readFileSync(file, "utf8"), "## Result")) > 0 : false
        const stalled = made || finished ? 0 : (stalls.get(id) ?? 0) + 1
        stalls.set(id, stalled)
        // A stretch tested something if a test ran since the last checkpoint (D-062).
        const tested = previous === undefined || (tests.get(id) ?? 0) > previous
        const untested = tested || finished ? 0 : (untestedRuns.get(id) ?? 0) + 1
        untestedRuns.set(id, untested)
        checkpoints.set(id, now)
        if (!file) {
          log(`${id} checkpoint: OpenCode's summary (no session file)`)
          return
        }
        trackNextStep(id, root, start, now)
        const ahead = gitAhead(root, file, start, nextSteps.get(id)?.changed, now)
        const summary = checkpoint(root, file, ownerMessages(event.messages), ahead, stalled, untested)
        if (!summary) {
          log(`${id} checkpoint: OpenCode's summary (Notes too thin)`)
          return
        }
        event.result = { summary, metadata: { flagwire: "notes-checkpoint" } }
        const stale = ahead.length > 0 ? ", git ahead of Next step" : ""
        const idle = (stalled > 0 ? `, stalled ${stalled}` : "") + (untested > 0 ? `, untested ${untested}` : "")
        log(`${id} checkpoint: from ${path.relative(root, file)} (${summary.length} chars${stale}${idle})`)
      } catch (error) {
        log(`compaction hook error: ${error}`)
      }
    })
  },
})
