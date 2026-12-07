#!/usr/bin/env python3
"""Measurements for a session file, from a sanitised OpenCode export (D-019).

Usage: python3 docs/metrics/session_stats.py docs/sessions/exports/<id>.json [--utc-offset 1]
       python3 docs/metrics/session_stats.py <unsanitised export outside the repo> --commands

Prints what the "Measurements" table needs: duration, tokens, tool calls and
failures, compactions, cut-off responses, long first-token waits and the
compaction summaries they match (Q9), generation speed against context size,
and uses of the tools D-020 counts. With --commands, also every tool call with
its target and the files read more than once (D-022, D-023). Standard library
only; runs on Python 3.8 or newer.
"""
import argparse
import collections
import datetime as dt
import json
import statistics

WAIT_S = 60           # a first-token wait longer than this is reported (Q9)
SPEED_MIN_TOKENS = 400  # responses shorter than this are too noisy for tok/s
COUNTED_TOOLS = ("websearch", "webfetch", "subagent", "question", "execute", "generate_image", "generate_video")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("export")
    ap.add_argument("--utc-offset", type=float, default=1.0, help="hours; 1 for Ljubljana in winter")
    ap.add_argument("--commands", action="store_true",
                    help="also list every tool call and repeated reads (needs an unsanitised export; D-022)")
    args = ap.parse_args()
    tz = dt.timezone(dt.timedelta(hours=args.utc_offset))

    def ctime(c, k):
        return (c.get("time") or {}).get(k) or 0

    def hms(ms):
        return dt.datetime.fromtimestamp(ms / 1000, tz).strftime("%H:%M:%S")

    with open(args.export) as f:
        d = json.load(f)
    info, msgs = d["info"], d["messages"]
    zero = {"input": 0, "output": 0, "reasoning": 0}
    for m in msgs:
        if m.get("type") in ("assistant", "compaction"):
            m["tokens"] = {**zero, **(m.get("tokens") or {})}
            m["time"] = m.get("time") or {}
    steps = [m for m in msgs if m.get("type") == "assistant"]
    comps = [m for m in msgs if m.get("type") == "compaction"]
    # A step that never finished (the owner interrupted it, or it failed) has no token
    # counts or end time: it counts as a step but stays out of the timings.
    done = [m for m in steps if m["time"].get("firstToken") and m["time"].get("completed")]
    unfinished = [m for m in steps if not (m["time"].get("firstToken") and m["time"].get("completed"))]

    start, end = info["time"]["created"], info["time"]["updated"]
    day = dt.datetime.fromtimestamp(start / 1000, tz).strftime("%Y-%m-%d")
    print(f"session   {info['id']}  {day} {hms(start)} to {hms(end)}  "
          f"({(end - start) / 60000:.0f} min)  outcome {info.get('outcome')}")

    t = {**zero, **(info.get("tokens") or {})}
    def total(ms, k):
        return sum(m["tokens"][k] for m in ms)
    seen_in = total(steps, "input") + total(comps, "input")
    seen_gen = sum(total(steps + comps, k) for k in ("output", "reasoning"))
    print(f"tokens    in {t['input']:,}  out {t['output']:,}  reasoning {t['reasoning']:,}  "
          f"(reasoning {t['reasoning'] / max(1, t['output'] + t['reasoning']):.0%} of generated)")
    print(f"          not in any step or compaction: in {t['input'] - seen_in:,}, "
          f"generated {t['output'] + t['reasoning'] - seen_gen:,}")

    tools = collections.Counter()
    failed = []
    first_write = None
    for m in steps:
        for c in m.get("content") or []:
            if c.get("type") != "tool":
                continue
            tools[c["name"]] += 1
            state = c.get("state", {})
            if state.get("status") != "completed":
                err = state.get("error", {})
                failed.append(f"{hms(ctime(c, 'created'))} {c['name']} {err.get('type', state.get('status'))}")
            if c["name"] in ("write", "edit") and first_write is None and ctime(c, "created"):
                first_write = ctime(c, "created")
    print(f"steps     {len(steps)}" + (f", {len(unfinished)} never finished, from "
          + ", ".join(hms(m["time"].get("created", start)) for m in unfinished) if unfinished else ""))
    print(f"tools     {sum(tools.values())}: " + ", ".join(f"{k} {v}" for k, v in tools.most_common()))
    print(f"failed    {len(failed)}" + "".join(f"\n          {x}" for x in failed))
    counted = {k: tools[k] for k in COUNTED_TOOLS if tools[k]}
    print(f"D-020     {counted if counted else 'none of ' + ', '.join(COUNTED_TOOLS)}")
    if first_write:
        print(f"first write or edit  {hms(first_write)}  ({(first_write - start) / 60000:.0f} min in)")

    # Compactions and the peak context reached before each one.
    peaks, peak = [], 0
    for m in msgs:
        if m.get("type") == "compaction":
            peaks.append(peak)
            peak = 0
        elif m.get("type") == "assistant":
            peak = max(peak, sum(m["tokens"][k] for k in ("input", "output", "reasoning")))
    print(f"compactions {len(comps)} at " + ", ".join(hms(m["time"]["created"]) for m in comps)
          + f"; peak context per stretch {', '.join(f'{p / 1000:.1f}K' for p in peaks + [peak])}")

    cut = [m for m in steps if m.get("finish") == "length"]
    print(f"cut off   {len(cut)}" + "".join(
        f"\n          {hms(m['time']['created'])} {m['tokens']['output'] + m['tokens']['reasoning']:,} tokens"
        for m in cut))

    def timing(m):
        tm, tk = m["time"], m["tokens"]
        gen = tk["output"] + tk["reasoning"]
        wait = (tm["firstToken"] - tm["created"]) / 1000
        stream = (tm["completed"] - tm["firstToken"]) / 1000
        tool_s = sum((ctime(c, "completed") - ctime(c, "ran")) / 1000
                     for c in m.get("content") or []
                     if c.get("type") == "tool" and ctime(c, "completed") and ctime(c, "ran"))
        return gen, wait, stream - tool_s

    pts = []
    for m in done:
        gen, _, gen_s = timing(m)
        if gen >= SPEED_MIN_TOKENS and m.get("finish") != "length" and gen_s > 1:
            pts.append((m["tokens"]["input"], gen / gen_s))
    median_speed = statistics.median(y for _, y in pts) if pts else 27.0

    # First-token waits. Sometimes OpenCode records the first token late, so part of the
    # "wait" was generation: whatever the stream couldn't hold at the median speed is
    # taken off the wait (S0 17:09:26). A wait whose stream ran at a normal speed stays
    # whole, however long the response (S1 10:49:43).
    waits, normal = [], []
    prev_ctx = None
    for m in done:
        tk = m["tokens"]
        gen, wait, gen_s = timing(m)
        wait -= max(0.0, gen / median_speed - gen_s)
        new = tk["input"] - prev_ctx if prev_ctx is not None else tk["input"]
        prev_ctx = tk["input"]
        if wait > WAIT_S:
            waits.append((hms(m["time"]["created"]), wait, tk["input"], new))
        else:
            normal.append(wait)
    print(f"waits >{WAIT_S}s {len(waits)}, {sum(w for _, w, _, _ in waits) / 60:.1f} min in all; "
          f"median wait of the other steps {statistics.median(normal):.1f} s")
    for when, w, ctx, new in waits:
        print(f"          {when}  {w:.0f} s  context {ctx / 1000:.1f}K  new {new / 1000:.1f}K")

    # Compaction summaries. With compaction.background on (OpenCode 2.3 and later), each
    # summary is written ahead of time, and with one prediction slot in LM Studio the
    # agent's next step waits for it (Q9). Match each wait above to a summary here.
    hid_in = t["input"] - seen_in
    hid_gen = t["output"] + t["reasoning"] - seen_gen
    print(f"summaries at {median_speed:.1f} tok/s (compare with the waits):")
    for m in comps:
        g = m["tokens"]["output"] + m["tokens"]["reasoning"]
        print(f"          applied {hms(m['time']['created'])}  in {m['tokens']['input'] / 1000:.1f}K  "
              f"generated {g:,}  about {g / median_speed:.0f} s")
    if hid_gen > 0:
        print(f"          outside the transcript (never applied, plus the session title)  in {hid_in / 1000:.1f}K  "
              f"generated {hid_gen:,}  about {hid_gen / median_speed:.0f} s")

    if args.commands:
        # Every tool call with its target, then the files read more than once (D-022, D-023).
        # An unsanitised export shows the targets; a sanitised one only "redacted".
        print("tool calls (time, tool, target):")
        reads = collections.Counter()
        for m in steps:
            for c in m.get("content") or []:
                if c.get("type") != "tool":
                    continue
                state = c.get("state", {})
                inp = state.get("input") or {}
                target = next((inp[k] for k in ("command", "filePath", "file_path", "path", "pattern")
                               if isinstance(inp.get(k), str)), json.dumps(inp)[:200])
                if c.get("name") == "read":
                    span = "".join(f" {k}={inp[k]}" for k in ("offset", "limit") if k in inp)
                    reads[target + span] += 1
                mark = "" if state.get("status") == "completed" else f"  [{state.get('status')}]"
                print(f"  {hms(ctime(c, 'created'))}  {c.get('name')}{mark}  {target}")
        again = [(n, p) for p, n in reads.items() if n > 1]
        print(f"files read more than once: {len(again)}")
        for n, p in sorted(again, reverse=True):
            print(f"  {n}x  {p}")

    if len(pts) >= 3:
        xs, ys = [p[0] for p in pts], [p[1] for p in pts]
        mx, my = statistics.mean(xs), statistics.mean(ys)
        sxy = sum((x - mx) * (y - my) for x, y in pts)
        sxx = sum((x - mx) ** 2 for x in xs)
        syy = sum((y - my) ** 2 for y in ys)
        b = sxy / sxx
        r = sxy / (sxx * syy) ** 0.5 if syy else 0.0
        print(f"speed     median {statistics.median(ys):.1f} tok/s over {len(pts)} responses; "
              f"{my - b * mx:.1f} {b * 1000:+.3f} per 1K context (r = {r:.2f}); "
              f"{my + b * (15000 - mx):.1f} at 15K, {my + b * (48000 - mx):.1f} at 48K")


if __name__ == "__main__":
    main()
