#!/usr/bin/env python3
"""Timing harness for the LCubS experiments.

Builds the Go binary, generates inputs with gen.py, runs the binary in
-csv mode on each input, and writes one CSV per experiment to results/.

Usage:
  python3 scripts/run_experiments.py <experiment> [--algo baseline] [--seeds 3]

Experiments:
  smoke    tiny sizes, checks the harness works (a few seconds)
  n        runtime vs string length n             (sigma = 4)
  sigma    runtime and |X| vs alphabet size sigma  (n = 120)
  planted  random strings vs strings with a planted cube (n = 120, sigma = 4)
  bounded  every letter occurs exactly t times (the k column holds t)
  nearcube a cube with d = n - 3k extra letters inserted (sigma = 4)
  ablation fasterAlgo with one idea switched off at a time (n = 120)
"""

import argparse
import csv
import os
import random
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(Path(__file__).resolve().parent))
import gen  # noqa: E402  (scripts/gen.py)

FIELDS = ["algo", "experiment", "type", "n", "sigma", "k", "seed",
          "x_len", "time_ms", "dp_cells", "heap_mb", "variant"]
TIMEOUT_S = 120  # a single run longer than this is recorded as a timeout


def build(algo):
    """Compile ./<algo> once so compile time is never measured."""
    exe = ROOT / "bin" / (algo + (".exe" if os.name == "nt" else ""))
    exe.parent.mkdir(exist_ok=True)
    subprocess.run(["go", "build", "-o", str(exe), "./" + algo], cwd=ROOT, check=True)
    return exe


def make_input(kind, n, sigma, seed, k=None):
    """Same strings as `gen.py --type kind --n n --sigma sigma --seed seed`."""
    rng = random.Random(seed)
    if kind == "random":
        return gen.gen_random(n, sigma, rng)
    if kind == "dna":
        return gen.gen_dna(n, rng)
    if kind == "planted":
        return gen.gen_planted(n, n // 6 if k is None else k, sigma, rng)
    if kind == "bounded":  # here k is t, the number of copies of each letter
        return gen.gen_bounded(n, k, rng)
    raise ValueError(kind)


def run_one(exe, s, flags=()):
    """Run the binary on s. Returns the parsed CSV fields, or None on timeout."""
    try:
        out = subprocess.run([str(exe), "-csv", *flags], input=s + "\n", capture_output=True,
                             text=True, timeout=TIMEOUT_S, check=True).stdout
    except subprocess.TimeoutExpired:
        return None
    n, x_len, time_ms, cells, heap_mb = out.strip().split(",")
    return {"n": int(n), "x_len": int(x_len), "time_ms": float(time_ms),
            "dp_cells": int(cells), "heap_mb": float(heap_mb)}


def run_grid(exe, algo, experiment, configs, seeds):
    """configs: list of dicts with keys type, n, sigma, k (k may be None)."""
    rows = []
    for cfg in configs:
        for seed in range(1, seeds + 1):
            s = make_input(cfg["type"], cfg["n"], cfg["sigma"], seed, cfg["k"])
            res = run_one(exe, s)
            if res is None:
                print(f"  {cfg['type']:8s} n={cfg['n']:4d} sigma={cfg['sigma']:2d} "
                      f"seed={seed}: TIMEOUT (> {TIMEOUT_S}s), skipping larger sizes")
                return rows
            row = {"algo": algo, "experiment": experiment, "type": cfg["type"],
                   "sigma": cfg["sigma"], "k": "" if cfg["k"] is None else cfg["k"],
                   "seed": seed, **res}
            rows.append(row)
            print(f"  {cfg['type']:8s} n={row['n']:4d} sigma={cfg['sigma']:2d} "
                  f"k={str(row['k']):>3s} seed={seed}  |X|={row['x_len']:3d}  "
                  f"time={row['time_ms']:10.2f} ms  heap={row['heap_mb']:.1f} MB")
    return rows


# ---------------------------------------------------------------- experiments

def exp_smoke(exe, algo, seeds):
    configs = [{"type": "random", "n": n, "sigma": 4, "k": None} for n in (5, 10, 20, 30)]
    return run_grid(exe, algo, "smoke", configs, seeds)


def exp_n(exe, algo, seeds):
    """Experiment 1: how runtime grows with n (expect slope ~5 on log-log)."""
    sizes = [10, 20, 30, 40, 60, 80, 100, 120, 150, 180, 210]
    if algo == "fasterAlgo":
        sizes += [250, 300, 350, 400]  # out of the baseline's reach
    configs = [{"type": "random", "n": n, "sigma": 4, "k": None} for n in sizes]
    return run_grid(exe, algo, "n", configs, seeds)


def exp_sigma(exe, algo, seeds):
    """Experiment 2: fixed n, vary alphabet size. The baseline does the same
    O(n^5) work for every sigma, while the answer |X| shrinks as sigma grows."""
    configs = [{"type": "random", "n": 120, "sigma": sg, "k": None}
               for sg in (2, 4, 8, 16, 26)]
    return run_grid(exe, algo, "sigma", configs, seeds)


def exp_planted(exe, algo, seeds):
    """Experiment 3: random strings vs strings containing a planted cube X·X·X
    with |X| = k. k = n/3 means the whole string is an exact cube."""
    n, sigma = 120, 4
    configs = [{"type": "random", "n": n, "sigma": sigma, "k": None}]
    configs += [{"type": "planted", "n": n, "sigma": sigma, "k": k}
                for k in (n // 12, n // 6, n // 4, n // 3)]
    return run_grid(exe, algo, "planted", configs, seeds)


def exp_bounded(exe, algo, seeds):
    """Experiment 4: every letter occurs exactly t times. First t = 3 with
    growing n, then n = 180 with growing t. sigma is n / t."""
    configs = [{"type": "bounded", "n": n, "sigma": n // 3, "k": 3}
               for n in (60, 120, 180, 240, 270)]
    configs += [{"type": "bounded", "n": 180, "sigma": 180 // t, "k": t}
                for t in (4, 6, 9, 12, 20)]
    return run_grid(exe, algo, "bounded", configs, seeds)


def exp_nearcube(exe, algo, seeds):
    """Experiment 5: near-cubes. A planted cube with |X| = k plus
    d = n - 3k random letters. First n = 120 with growing d (both
    algorithms), then d = 30 with growing n (fasterAlgo only: the
    baseline cannot finish these)."""
    n, sigma = 120, 4
    configs = [{"type": "planted", "n": n, "sigma": sigma, "k": (n - d) // 3}
               for d in (0, 6, 12, 24, 48, 72)]
    if algo == "fasterAlgo":
        configs += [{"type": "planted", "n": big, "sigma": sigma, "k": (big - 30) // 3}
                    for big in (300, 600, 1200, 2400)]
    return run_grid(exe, algo, "nearcube", configs, seeds)


def exp_ablation(exe, algo, seeds):
    """Experiment 6: what each idea contributes. Runs the baseline, then
    fasterAlgo with one idea switched off at a time, then with all on."""
    base = build("baseline")
    variants = [("baseline", base, []),
                ("no canonical cuts", exe, ["-no-canonical"]),
                ("no bound ordering", exe, ["-no-bound"]),
                ("no match graph", exe, ["-no-graph"]),
                ("no target pruning", exe, ["-no-prune"]),
                ("no pairwise bound", exe, ["-no-pairwise"]),
                ("all five ideas", exe, [])]
    configs = [{"type": "random", "n": 150, "sigma": 4, "k": None},
               {"type": "random", "n": 120, "sigma": 26, "k": None},
               {"type": "planted", "n": 120, "sigma": 4, "k": 30}]
    rows = []
    for cfg in configs:
        for name, binary, flags in variants:
            for seed in range(1, seeds + 1):
                s = make_input(cfg["type"], cfg["n"], cfg["sigma"], seed, cfg["k"])
                res = run_one(binary, s, flags)
                rows.append({"algo": algo, "experiment": "ablation", "type": cfg["type"],
                             "sigma": cfg["sigma"], "k": "" if cfg["k"] is None else cfg["k"],
                             "seed": seed, "variant": name, **res})
                print(f"  {cfg['type']:8s} sigma={cfg['sigma']:2d} {name:18s} seed={seed}  "
                      f"|X|={res['x_len']:3d}  time={res['time_ms']:9.3f} ms  work={res['dp_cells']}")
    return rows


EXPERIMENTS = {
    "smoke": exp_smoke,
    "n": exp_n,
    "sigma": exp_sigma,
    "planted": exp_planted,
    "bounded": exp_bounded,
    "nearcube": exp_nearcube,
    "ablation": exp_ablation,
}


def main():
    p = argparse.ArgumentParser(description="Run LCubS timing experiments.")
    p.add_argument("experiment", choices=sorted(EXPERIMENTS))
    p.add_argument("--algo", default="baseline", choices=["baseline", "fasterAlgo"])
    p.add_argument("--seeds", type=int, default=3, help="inputs per configuration")
    args = p.parse_args()

    exe = build(args.algo)
    print(f"running experiment '{args.experiment}' with {args.algo} ({args.seeds} seeds)")
    rows = EXPERIMENTS[args.experiment](exe, args.algo, args.seeds)

    out = ROOT / "results" / f"{args.algo}_{args.experiment}.csv"
    out.parent.mkdir(exist_ok=True)
    with open(out, "w", newline="") as f:
        w = csv.DictWriter(f, fieldnames=FIELDS)
        w.writeheader()
        w.writerows(rows)
    print(f"wrote {len(rows)} rows to {out.relative_to(ROOT)}")


if __name__ == "__main__":
    main()

