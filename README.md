# CMPT 360 Project: Longest Cubic Subsequence (LCubS)

Given a sequence S, find a longest subsequence of the form X·X·X.

Example: for `S = atcgtatgcatgca` the optimal cube has length 9,
for example `atg·atg·atg`.

## Repository layout

| Path | Contents |
|---|---|
| `baseline/baseline.go` | Baseline exact algorithm: try every cut pair, LCS3 on the three pieces, O(n⁵) |
| `baseline/baseline_test.go` | Unit tests and a brute-force cross-check |
| `fasterAlgo/fasterAlgo.go` | Faster algorithm (in progress) |
| `scripts/gen.py` | Input generator (random, DNA, planted cubes) |
| `data/` | Sample inputs |
| `results/`, `figures/` | Experiment output and plots |
| `report/` | Report source |

## Requirements

- Go 1.21 or newer
- Python 3 (for the scripts)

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

## Testing

```bash
go test -v ./baseline
```

This runs hand-checked LCS3 and LCubS cases, checks that the
reconstructed X·X·X is a subsequence of the input, and compares the
baseline against a brute-force search on 300 random strings with n ≤ 14.

## Generating inputs

```bash
python3 scripts/gen.py --type random  --n 50 --sigma 4 --seed 1
python3 scripts/gen.py --type dna     --n 50 --seed 2
python3 scripts/gen.py --type planted --n 60 --k 10 --sigma 4 --seed 3
```

