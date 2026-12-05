// flagwire harness: an OpenCode 2.4.1 plugin, loaded from .opencode/plugins/ (D-027).
// Locked (tests/LOCKED): it changes only as a logged intervention, and the agent can't edit it.
//
// It does three things and nothing else:
// 1. Checkpoints. When OpenCode compacts the conversation, the checkpoint is built from the agent's own
//    session file (Plan and Notes), the owner's messages and git, instead of a summary the model writes.
//    If the Notes are too thin to carry the work, OpenCode writes its usual summary.
// 2. Reminders. A short note, marked [flagwire harness], is added to the latest tool result when nothing
//    under src/ has changed for CODE_MINUTES, or the session file hasn't changed for NOTES_MINUTES.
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
const LIMITS = { codeMinutes: 20, notesMinutes: 15, minNoteLines: 3 }
const TEST_LIMITS = { codeMinutes: 0, notesMinutes: 0, minNoteLines: 0 }
const MAX_NOTES_CHARS = 16_000
const STRIP_OLD_REASONING = false
const KEEP_REASONING = 2
const OWNER_HEADING = "## The owner's messages (verbatim)"
const SESSION_FILE = /^\d{4}-\d{2}-\d{2}-S\d+-\d+\.md$/
const TEST_FLAG = path.join(os.homedir(), ".config", "opencode", "flagwire-harness-test")
const LOG = path.join(os.homedir(), ".cache", "flagwire-harness.log")

type Part = { type?: string; [key: string]: any }
type Msg = { role: string; content: any; metadata?: Record<string, unknown>; [key: string]: any }

// When the plugin first saw each OpenCode session.
const started = new Map<string, number>()
// The most steps whose reasoning was dropped in one request, per session: logged when it grows.
const stripped = new Map<string, number>()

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
    }).trim()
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

// The session file this OpenCode session writes: the newest one changed since the session started.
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

function checkpoint(root: string, file: string, owner: string[]): string | undefined {
  const text = readFileSync(file, "utf8")
  const plan = section(text, "## Plan")
  let notes = section(text, "## Notes")
  if (substantive(notes) < limits().minNoteLines) return undefined
  if (notes.length > MAX_NOTES_CHARS) {
    notes = notes.slice(0, MAX_NOTES_CHARS) + "\n(Notes cut here at 16,000 characters: keep them shorter.)"
  }
  const rel = path.relative(root, file)
  return [
    "## How this checkpoint was made",
    `${TAG} The conversation before this point was replaced by your own session file, ${rel}, copied just now, ` +
      "and the repository state from git. Your Notes are your memory: trust them. Don't open the spec, the tests " +
      "or the fixtures again unless a failing test's output names a line. Continue from the next step in your " +
      "Notes: write, edit or run a test. The one read allowed is a src/ file that you change in the very next " +
      "tool call.",
    "",
    OWNER_HEADING,
    ...(owner.length > 0 ? owner.map((message) => `- ${message}`) : ["(none)"]),
    "",
    `## Your Plan (${rel})`,
    plan || "(empty)",
    "",
    `## Your Notes (${rel})`,
    notes,
    "",
    "## Git, just now",
    "$ git log --oneline -5",
    git(root, ["log", "--oneline", "-5"]) || "(no commits)",
    "$ git status --short",
    git(root, ["status", "--short"]) || "(clean)",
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

// The reminders due now, if any.
function reminders(root: string, start: number, now: number): string[] {
  const limit = limits()
  const out: string[] = []
  const file = sessionFile(root, start)
  const done = file ? substantive(section(readFileSync(file, "utf8"), "## Result")) > 0 : false
  const codeIdle = minutes(now - Math.max(start, lastSrcChange(root)))
  if (!done && codeIdle >= limit.codeMinutes) {
    out.push(
      `${TAG} ${codeIdle} minutes without a change under src/. Stop reading and planning. Write the code for the ` +
        "current test now with the write or edit tool, then make build and run the test: its failure output tells " +
        "you what is missing.",
    )
  }
  if (!file) {
    if (minutes(now - start) >= limit.notesMinutes) {
      out.push(
        `${TAG} You have no session file yet. Copy docs/sessions/TEMPLATE.md to ` +
          "docs/sessions/<date>-<slice>-<n>.md and fill in Plan now (AGENTS.md).",
      )
    }
  } else {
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
        const due = reminders(root, started.get(id)!, now)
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
        const file = sessionFile(root, started.get(id) ?? Date.now())
        if (!file) {
          log(`${id} checkpoint: OpenCode's summary (no session file)`)
          return
        }
        const summary = checkpoint(root, file, ownerMessages(event.messages))
        if (!summary) {
          log(`${id} checkpoint: OpenCode's summary (Notes too thin)`)
          return
        }
        event.result = { summary, metadata: { flagwire: "notes-checkpoint" } }
        log(`${id} checkpoint: from ${path.relative(root, file)} (${summary.length} chars)`)
      } catch (error) {
        log(`compaction hook error: ${error}`)
      }
    })
  },
})
