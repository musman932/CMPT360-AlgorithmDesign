#!/usr/bin/env python3
"""Find the largest n an algorithm solves within a time limit.

Doubles n until a run exceeds the limit, then binary-searches between the
last passing and first failing n. Inputs are random strings over sigma = 4
(seed 1), the same family as experiment 1.

Usage:
  python3 scripts/find_limit.py [--algo baseline] [--limit 60] [--start 50] [--tol 5]

Writes results/<algo>_limits.md.
"""

import argparse
import platform
import subprocess
import time
from pathlib import Path

import run_experiments as rx  # scripts/run_experiments.py

ROOT = Path(__file__).resolve().parent.parent


def probe(exe, n, limit):
    """Run once on a random string of length n. Returns the CSV fields,
    or None if the run took longer than `limit` seconds."""
    s = rx.make_input("random", n, 4, seed=1)
    start = time.time()
    try:
        out = subprocess.run([str(exe), "-csv"], input=s + "\n", capture_output=True,
                             text=True, timeout=limit, check=True).stdout
    except subprocess.TimeoutExpired:
        print(f"  n={n:5d}: over {limit}s")
        return None
    _, x_len, time_ms, cells, heap_mb = out.strip().split(",")
    print(f"  n={n:5d}: {float(time_ms) / 1000:7.2f} s  (wall {time.time() - start:.1f} s)  "
          f"|X|={x_len}  heap={heap_mb} MB")
    return {"n": n, "x_len": int(x_len), "time_s": float(time_ms) / 1000,
            "dp_cells": int(cells), "heap_mb": float(heap_mb)}


def main():
    p = argparse.ArgumentParser(description="Largest n solvable within a time limit.")
    p.add_argument("--algo", default="baseline", choices=["baseline", "fasterAlgo"])
    p.add_argument("--limit", type=float, default=60, help="time limit in seconds")
    p.add_argument("--start", type=int, default=50, help="first n to try")
    p.add_argument("--tol", type=int, default=5, help="stop when the gap is at most this")
    args = p.parse_args()

    exe = rx.build(args.algo)
    print(f"finding largest n for {args.algo} within {args.limit:.0f} s")

    # Phase 1: doubling.
    best, n = None, args.start
    while (res := probe(exe, n, args.limit)) is not None:
        best, n = res, n * 2
    lo, hi = (best["n"] if best else 0), n

    # Phase 2: binary search on (lo, hi).
    while hi - lo > args.tol:
        mid = (lo + hi) // 2
        res = probe(exe, mid, args.limit)
        if res is None:
            hi = mid
        else:
            best, lo = res, mid

    out = ROOT / "results" / f"{args.algo}_limits.md"
    out.parent.mkdir(exist_ok=True)
    with open(out, "w") as f:
        f.write(f"# Scalability limit: {args.algo}\n\n")
        f.write(f"- Time limit: {args.limit:.0f} s per run\n")
        f.write("- Input: random string, sigma = 4, seed 1\n")
        f.write(f"- Machine: {platform.platform()}, {platform.processor() or platform.machine()}\n\n")
        if best:
            f.write(f"| largest n solved | time (s) | answer \\|X\\| | DP cells | heap (MB) |\n")
            f.write("|---|---|---|---|---|\n")
            f.write(f"| {best['n']} | {best['time_s']:.2f} | {best['x_len']} | "
                    f"{best['dp_cells']:,} | {best['heap_mb']:.1f} |\n\n")
            f.write(f"n = {hi} did not finish within the limit.\n")
        else:
            f.write("No tested n finished within the limit.\n")
    print(f"largest n within {args.limit:.0f} s: {best['n'] if best else 'none'}")
    print(f"wrote {out.relative_to(ROOT)}")


if __name__ == "__main__":
    main()

