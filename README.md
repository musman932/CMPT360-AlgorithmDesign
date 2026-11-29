# CMPT 360 Project: Longest Cubic Subsequence (LCubS)

Given a sequence S, find a longest subsequence of the form X·X·X.

Example: for `S = atcgtatgcatgca` the optimal cube has length 9,
for example `atg·atg·atg`.

## Quick start

Needs Go 1.23.4 or newer (see `go.mod`); there are no third-party Go
packages. From this folder:

```bash
go run ./baseline   < data/handout_example.txt   # baseline, O(n^5)
go run ./fasterAlgo < data/handout_example.txt   # faster exact algorithm
go test ./baseline ./fasterAlgo                  # all correctness tests (a few seconds)
```

Any string can also be passed directly, e.g. `go run ./fasterAlgo tagctagctagc`.
The Python scripts below are only needed to rerun the experiments
(`pip install -r requirements.txt`).

## Repository layout

| Path | Contents |
|---|---|
| `baseline/baseline.go` | Baseline exact algorithm: try every cut pair, LCS3 on the three pieces, O(n⁵) |
| `baseline/baseline_test.go` | Unit tests and a brute-force cross-check |
| `fasterAlgo/fasterAlgo.go` | Faster exact algorithm: canonical cuts, upper bounds, match graph, target pruning, pairwise-LCS bound |
| `fasterAlgo/fasterAlgo_test.go` | Unit tests and cross-checks against brute force and the all-cuts search |
| `scripts/gen.py` | Input generator (random, DNA, planted cubes, bounded occurrences) |
| `scripts/run_experiments.py` | Timing harness, one CSV per experiment |
| `scripts/plot.py` | Figures from the CSV files |
| `scripts/find_limit.py` | Largest n solvable within a time limit |
| `scripts/compare.py` | Checks both programs give the same \|X\| on shared inputs; prints speed-ups |
| `data/` | Sample inputs |
| `results/`, `figures/` | Experiment output used in the report, and plots |

## Requirements

- Go 1.23.4 or newer
- Python 3 with matplotlib, pandas and numpy (only for the experiment scripts)

## Running the baseline

Pass the string as an argument, or on the first line of stdin:

```bash
go run ./baseline atcgtatgcatgca
go run ./baseline < data/handout_example.txt
```

Expected output on the handout example:

```
input:  atcgtatgcatgca (n=14)
cuts:   i=3, j=9  ->  "atc" | "gtatgc" | "atgca"
X:      "atc" (|X| = 3)
cube:   atc·atc·atc (length 9)
```

The baseline returns *a* longest cubic subsequence. Here it finds
`atc·atc·atc`, which has the same optimal length 9 as the handout's
`atg·atg·atg`; both are subsequences of S.

## Running the faster algorithm

Same input conventions as the baseline:

```bash
go run ./fasterAlgo atcgtatgcatgca
go run ./fasterAlgo < data/handout_example.txt
```

Expected output on the handout example:

```
input:  atcgtatgcatgca (n=14)
cuts:   i=6, j=10  ->  "atcgta" | "tgca" | "tgca"
X:      "tca" (|X| = 3)
cube:   tca·tca·tca (length 9)
search: upper bound 4, 2 stages, 1 cuts solved, 10 graph nodes
bounds: 1 cuts skipped by the pairwise-LCS bound (128 LCS cells)
```

It is exact, like the baseline, and may return a different cube of the
same optimal length. The five ideas it uses:

1. **Canonical cuts**: only cut pairs that sit right after the same letter.
2. **Upper bounds**: cuts are tried in decreasing order of a letter-count
   bound, and the search stops when the bound cannot beat the best answer.
3. **Match graph**: each cut is solved as a longest path found by
   depth-first search with memoisation, instead of a full LCS3 table.
4. **Target pruning**: graph nodes that cannot be part of an answer of the
   length being looked for are skipped.
5. **Pairwise-LCS bound**: a cut is skipped if the LCS of some pair of its
   pieces is already below the target. Its tables are only built while
   they cost no more than the graph search.

Each idea can be switched off to measure what it contributes:

```bash
go run ./fasterAlgo -no-canonical < data/random_n30.txt
go run ./fasterAlgo -no-bound     < data/random_n30.txt
go run ./fasterAlgo -no-graph     < data/random_n30.txt
go run ./fasterAlgo -no-prune     < data/random_n30.txt
go run ./fasterAlgo -no-pairwise  < data/random_n30.txt
```

## Testing

```bash
go test -v ./baseline
go test -v ./fasterAlgo
```

The baseline tests run hand-checked LCS3 and LCubS cases, check that the
reconstructed X·X·X is a subsequence of the input, and compare the
baseline against a brute-force search on 300 random strings with n ≤ 14.

The fasterAlgo tests compare it against the same brute force and against
the all-cuts search on random, planted and bounded-occurrence strings,
test each idea on its own, and check that every combination of
switched-off ideas still gives the optimal length.

## Generating inputs

```bash
python3 scripts/gen.py --type random  --n 50 --sigma 4 --seed 1
python3 scripts/gen.py --type dna     --n 50 --seed 2
python3 scripts/gen.py --type planted --n 60 --k 10 --sigma 4 --seed 3
python3 scripts/gen.py --type bounded --n 60 --t 3 --seed 4
```

## Experiments

Each run writes `results/<algo>_<experiment>.csv`. Use `--algo baseline`
(default) or `--algo fasterAlgo`.

```bash
python3 scripts/run_experiments.py n        --algo fasterAlgo   # runtime vs n
python3 scripts/run_experiments.py sigma    --algo fasterAlgo   # alphabet size
python3 scripts/run_experiments.py planted  --algo fasterAlgo   # planted cubes
python3 scripts/run_experiments.py bounded  --algo fasterAlgo   # each letter t times
python3 scripts/run_experiments.py nearcube --algo fasterAlgo   # cube + d extra letters
python3 scripts/run_experiments.py ablation --algo fasterAlgo   # one idea off at a time
python3 scripts/plot.py                                         # figures/fig1..fig6
python3 scripts/find_limit.py --algo fasterAlgo --limit 60      # largest n in 60 s
python3 scripts/compare.py                                      # same answers + speed-ups
```

On Windows use `python` instead of `python3`.

