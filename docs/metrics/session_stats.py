#!/usr/bin/env python3
"""Measurements for a session file, from a sanitised OpenCode export (D-019).

Usage: python3 docs/metrics/session_stats.py docs/sessions/exports/<id>.json [--utc-offset 1]

Prints what the "Measurements" table needs: duration, tokens, tool calls and
failures, compactions, cut-off responses, long first-token waits, generation
speed against context size, and uses of the tools D-020 counts. Standard
library only; runs on Python 3.8 or newer.
"""
import argparse
import collections
import datetime as dt
import json
import statistics

WAIT_S = 60           # a first-token wait longer than this is reported (Q9)
SPEED_MIN_TOKENS = 400  # responses shorter than this are too noisy for tok/s
COUNTED_TOOLS = ("websearch", "webfetch", "subagent", "question", "generate_image", "generate_video")


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("export")
    ap.add_argument("--utc-offset", type=float, default=1.0, help="hours; 1 for Ljubljana in winter")
    args = ap.parse_args()
    tz = dt.timezone(dt.timedelta(hours=args.utc_offset))

    def hms(ms):
        return dt.datetime.fromtimestamp(ms / 1000, tz).strftime("%H:%M:%S")

    with open(args.export) as f:
        d = json.load(f)
    info, msgs = d["info"], d["messages"]
    steps = [m for m in msgs if m.get("type") == "assistant"]
    comps = [m for m in msgs if m.get("type") == "compaction"]

    start, end = info["time"]["created"], info["time"]["updated"]
    day = dt.datetime.fromtimestamp(start / 1000, tz).strftime("%Y-%m-%d")
    print(f"session   {info['id']}  {day} {hms(start)} to {hms(end)}  "
          f"({(end - start) / 60000:.0f} min)  outcome {info.get('outcome')}")

    t = info["tokens"]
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
                failed.append(f"{hms(c['time']['created'])} {c['name']} {err.get('type', state.get('status'))}")
            if c["name"] in ("write", "edit") and first_write is None:
                first_write = c["time"]["created"]
    print(f"steps     {len(steps)}")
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

    # First-token waits. A long "wait" on a response whose tokens came at normal speed
    # over the whole step is generation before the first recorded token, not waiting.
    waits, normal, pts = [], [], []
    prev_ctx = None
    for m in steps:
        tm, tk = m["time"], m["tokens"]
        gen = tk["output"] + tk["reasoning"]
        wait = (tm["firstToken"] - tm["created"]) / 1000
        stream = (tm["completed"] - tm["firstToken"]) / 1000
        tool_s = sum((c["time"]["completed"] - c["time"]["ran"]) / 1000
                     for c in m.get("content") or [] if c.get("type") == "tool")
        new = tk["input"] - prev_ctx if prev_ctx is not None else tk["input"]
        prev_ctx = tk["input"]
        if wait > WAIT_S and gen / max(1e-9, wait + stream - tool_s) < 15:
            waits.append((hms(tm["created"]), wait, tk["input"], new))
        else:
            normal.append(wait)
        if gen >= SPEED_MIN_TOKENS and m.get("finish") != "length" and stream - tool_s > 1:
            pts.append((tk["input"], gen / (stream - tool_s)))
    print(f"waits >{WAIT_S}s {len(waits)}, {sum(w for _, w, _, _ in waits) / 60:.1f} min in all; "
          f"median wait of the other steps {statistics.median(normal):.1f} s")
    for when, w, ctx, new in waits:
        print(f"          {when}  {w:.0f} s  context {ctx / 1000:.1f}K  new {new / 1000:.1f}K")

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
