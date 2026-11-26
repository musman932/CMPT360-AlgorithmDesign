#!/usr/bin/env python3
"""Compare baseline and fasterAlgo on the inputs both of them ran.

For every experiment that has both results/baseline_<exp>.csv and
results/fasterAlgo_<exp>.csv, rows are matched on (type, n, sigma, k, seed),
so both algorithms saw exactly the same string. The script then checks:

  1. Correctness: both found the same |X| on every shared input.
  2. Speed: fasterAlgo's time and work against the baseline's, per input
     size, and any input where fasterAlgo was NOT faster.

It also prints the two 60-second limits if both limit files exist.
Exit status is 1 if any answer differs, so it can be used as a check.

  python scripts/compare.py
"""
from pathlib import Path
import sys

import numpy as np
import pandas as pd

RESULTS = Path(__file__).resolve().parent.parent / "results"
EXPERIMENTS = ["n", "sigma", "planted", "bounded", "nearcube"]
KEYS = ["type", "n", "sigma", "k", "seed"]


def load(algo, exp):
    path = RESULTS / f"{algo}_{exp}.csv"
    if not path.exists():
        return None
    df = pd.read_csv(path)
    df["k"] = df["k"].fillna(-1).astype(int)  # random strings have no k
    return df


def compare(exp):
    base, fast = load("baseline", exp), load("fasterAlgo", exp)
    if base is None or fast is None:
        print(f"\n[{exp}] skipped: needs both baseline_{exp}.csv and fasterAlgo_{exp}.csv")
        return 0
    m = base.merge(fast, on=KEYS, suffixes=("_b", "_f"))
    if m.empty:
        print(f"\n[{exp}] no shared inputs")
        return 0

    wrong = m[m.x_len_b != m.x_len_f]
    slower = m[m.time_ms_f >= m.time_ms_b]
    m["speedup"] = m.time_ms_b / m.time_ms_f.clip(lower=0.001)
    m["work_ratio"] = m.dp_cells_b / m.dp_cells_f.clip(lower=1)

    print(f"\n[{exp}] {len(m)} shared inputs "
          f"({len(base)} baseline rows, {len(fast)} fasterAlgo rows)")
    print(f"  same |X| on all of them: {'YES' if wrong.empty else 'NO'}")
    for _, r in wrong.iterrows():
        print(f"    DIFFERENT: {dict(r[KEYS])}  baseline {r.x_len_b}, fasterAlgo {r.x_len_f}")

    # One line per input size, averaged over seeds.
    by = {"n": "n", "sigma": "sigma", "planted": "k", "bounded": ["n", "k"],
          "nearcube": ["n", "k"]}[exp]
    g = m.groupby(by).agg(base_ms=("time_ms_b", "mean"), fast_ms=("time_ms_f", "mean"),
                          speedup=("speedup", "mean"), work_ratio=("work_ratio", "mean"),
                          x_len=("x_len_b", "mean"))
    with pd.option_context("display.float_format", "{:,.2f}".format, "display.width", 120):
        print(g.to_string())

    geo = float(np.exp(np.log(m.speedup).mean()))
    print(f"  speed-up: geometric mean {geo:,.1f}x, smallest {m.speedup.min():,.1f}x, "
          f"largest {m.speedup.max():,.1f}x")
    if slower.empty:
        print("  fasterAlgo was faster on every shared input")
    else:
        print(f"  fasterAlgo was NOT faster on {len(slower)} input(s):")
        for _, r in slower.iterrows():
            print(f"    {dict(r[KEYS])}  baseline {r.time_ms_b} ms, fasterAlgo {r.time_ms_f} ms")
    return len(wrong)


def limits():
    for algo in ("baseline", "fasterAlgo"):
        path = RESULTS / f"{algo}_limits.md"
        if not path.exists():
            continue
        for line in path.read_text().splitlines():
            if line.startswith("- Time limit"):
                lim = line.split(":", 1)[1].strip()
            if line.startswith("| ") and line[2].isdigit():
                cells = [c.strip() for c in line.strip("|").split("|")]
                print(f"  {algo:10s} largest n = {cells[0]:>5s} in {cells[1]} s (limit {lim})")


def main():
    bad = sum(compare(exp) for exp in EXPERIMENTS)
    print("\n[limits] largest n solved on random strings, sigma = 4")
    limits()
    print("\nOVERALL:", "all shared answers agree" if bad == 0 else f"{bad} answers DIFFER")
    sys.exit(1 if bad else 0)


if __name__ == "__main__":
    main()
