# Scalability limit: baseline

- Time limit: 60 s per run
- Input: random string, sigma = 4, seed 1
- Machine: Linux-6.6.87.2-microsoft-standard-WSL2-x86_64-with-glibc2.39, x86_64

| largest n solved | time (s) | answer \|X\| | DP cells | heap (MB) |
|---|---|---|---|---|
| 346 | 59.38 | 63 | 41,321,978,664 | 15.5 |

n = 350 did not finish within the limit.
