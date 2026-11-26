#!/usr/bin/env python3
"""Input generator for the Longest Cubic Subsequence (LCubS) experiments.

Prints one string of length n to stdout (or to --out).

Types:
  random   uniform letters from the first sigma letters of the alphabet
  dna      uniform letters from "acgt" (sigma is fixed at 4)
  planted  a random block X of length k, written as X+X+X, with
           n - 3k random letters inserted at random positions.
           The optimal |X| is therefore at least k.
  bounded  n // t different letters, each exactly t times, shuffled.
           Uses letters, digits, then punctuation, so n // t <= 94.

Examples:
  python3 scripts/gen.py --type random --n 50 --sigma 4 --seed 1
  python3 scripts/gen.py --type dna --n 100 --seed 7
  python3 scripts/gen.py --type planted --n 60 --k 10 --sigma 4 --seed 3
  python3 scripts/gen.py --type bounded --n 60 --t 3 --seed 4
"""

import argparse
import random
import string
import sys

ALPHABET = string.ascii_lowercase  # up to 26 symbols
DNA = "acgt"
# 94 symbols without spaces: letters and digits first, then punctuation.
PRINTABLE = string.ascii_letters + string.digits + string.punctuation


def gen_random(n, sigma, rng):
    letters = ALPHABET[:sigma]
    return "".join(rng.choice(letters) for _ in range(n))


def gen_dna(n, rng):
    return "".join(rng.choice(DNA) for _ in range(n))


def gen_planted(n, k, sigma, rng):
    letters = ALPHABET[:sigma]
    x = [rng.choice(letters) for _ in range(k)]
    s = x * 3
    # Insert the remaining n - 3k letters at random positions.
    for _ in range(n - 3 * k):
        s.insert(rng.randint(0, len(s)), rng.choice(letters))
    return "".join(s)


def gen_bounded(n, t, rng):
    s = [ch for ch in PRINTABLE[:n // t] for _ in range(t)]
    rng.shuffle(s)
    return "".join(s)


def main():
    p = argparse.ArgumentParser(description="Generate LCubS test inputs.")
    p.add_argument("--type", choices=["random", "dna", "planted", "bounded"], default="random")
    p.add_argument("--n", type=int, required=True, help="string length")
    p.add_argument("--sigma", type=int, default=4, help="alphabet size (1-26)")
    p.add_argument("--k", type=int, default=None,
                   help="planted block length (planted only, default n // 6)")
    p.add_argument("--t", type=int, default=3,
                   help="copies of each letter (bounded only)")
    p.add_argument("--seed", type=int, default=0, help="random seed")
    p.add_argument("--out", default=None, help="write to this file instead of stdout")
    args = p.parse_args()

    if args.n < 0:
        p.error("--n must be non-negative")
    if not 1 <= args.sigma <= len(ALPHABET):
        p.error(f"--sigma must be between 1 and {len(ALPHABET)}")

    rng = random.Random(args.seed)

    if args.type == "random":
        s = gen_random(args.n, args.sigma, rng)
    elif args.type == "dna":
        s = gen_dna(args.n, rng)
    elif args.type == "bounded":
        if args.t < 1 or args.n // args.t > len(PRINTABLE):
            p.error(f"--t must be >= 1 and n // t <= {len(PRINTABLE)}")
        s = gen_bounded(args.n, args.t, rng)
    else:
        k = args.n // 6 if args.k is None else args.k
        if k < 0 or 3 * k > args.n:
            p.error("--k must satisfy 0 <= 3k <= n")
        s = gen_planted(args.n, k, args.sigma, rng)

    if args.out:
        with open(args.out, "w") as f:
            f.write(s + "\n")
    else:
        sys.stdout.write(s + "\n")


if __name__ == "__main__":
    main()
