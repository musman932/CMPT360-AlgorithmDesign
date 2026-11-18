package main

import (
	"math/rand"
	"strings"
	"testing"
)

// allCutsLCubS is the baseline's unrestricted cut loop, kept here as a
// reference to check that the faster algorithm never loses the optimum.
func allCutsLCubS(s string) int {
	best, n := 0, len(s)
	for i := 0; i <= n; i++ {
		for j := i; j <= n; j++ {
			best = max(best, lcs3Len(s[:i], s[i:j], s[j:]))
		}
	}
	return best
}

// bruteLCubS returns the optimal |X| by checking every subsequence of s
// (2^n of them). Only usable for small n.
func bruteLCubS(s string) int {
	n := len(s)
	best := 0
	buf := make([]byte, 0, n)
	for mask := 0; mask < 1<<n; mask++ {
		buf = buf[:0]
		for i := 0; i < n; i++ {
			if mask&(1<<i) != 0 {
				buf = append(buf, s[i])
			}
		}
		m := len(buf)
		if m%3 != 0 || m/3 <= best {
			continue
		}
		k := m / 3
		x := string(buf[:k])
		if string(buf[k:2*k]) == x && string(buf[2*k:]) == x {
			best = k
		}
	}
	return best
}

func isSubsequence(t, s string) bool {
	p := 0
	for i := 0; i < len(s) && p < len(t); i++ {
		if s[i] == t[p] {
			p++
		}
	}
	return p == len(t)
}

func randomString(rng *rand.Rand, n, sigma int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte('a' + rng.Intn(sigma))
	}
	return string(b)
}

func TestKnownCases(t *testing.T) {
	cases := []struct {
		s    string
		want int
	}{
		{"", 0}, {"a", 0}, {"abc", 0}, {"aaa", 1}, {"abab", 0}, {"ababab", 2},
		{"aaaaaaa", 2}, {"abcabcabc", 3}, {"aabbaabbaabb", 4}, {"atcgtatgcatgca", 3},
	}
	for _, tc := range cases {
		s := tc.s
		x, _, _, _ := solve(s)
		if len(x) != tc.want {
			t.Errorf("solve(%q): |X| = %d, want %d", tc.s, len(x), tc.want)
		}
	}
}

// The faster algorithm must give the same answer as trying every cut.
func TestMatchesAllCuts(t *testing.T) {
	rng := rand.New(rand.NewSource(16))
	const trials = 200
	for trial := 0; trial < trials; trial++ {
		n := rng.Intn(31) // 0..30
		sigma := 2 + rng.Intn(3)
		s := randomString(rng, n, sigma)

		want := allCutsLCubS(s)
		x, _, _, _ := solve(s)
		if len(x) != want {
			t.Fatalf("s=%q: fasterAlgo |X|=%d, all cuts |X|=%d", s, len(x), want)
		}
		if !isSubsequence(strings.Repeat(x, 3), s) {
			t.Fatalf("s=%q: %q·%q·%q is not a subsequence", s, x, x, x)
		}
	}
	t.Logf("fasterAlgo matched all cuts on %d random strings (n <= 30)", trials)
}

// Independent check: compare with a brute force over all 2^n subsequences.
func TestAgainstBrute(t *testing.T) {
	rng := rand.New(rand.NewSource(360))
	const trials = 300
	for trial := 0; trial < trials; trial++ {
		n := rng.Intn(15)        // 0..14
		sigma := 1 + rng.Intn(4) // 1..4
		s := randomString(rng, n, sigma)

		want := bruteLCubS(s)
		x, _, _, _ := solve(s)
		if len(x) != want {
			t.Fatalf("s=%q: fasterAlgo |X|=%d, brute force |X|=%d", s, len(x), want)
		}
	}
	t.Logf("fasterAlgo matched brute force on %d random strings (n <= 14)", trials)
}

// The global bound sum(count/3) is never below the true answer, and
// letters with fewer than 3 copies are ignored.
func TestUpperBound(t *testing.T) {
	for _, tc := range []struct {
		s       string
		letters string
		upper   int
	}{
		{"", "", 0}, {"abcabc", "", 0}, {"aaa", "a", 1}, {"aaabbbc", "ab", 2},
		{"aaaaaaa", "a", 2}, {"atcgtatgcatgca", "acgt", 4},
	} {
		s := tc.s
		sv := newSolver(s)
		if string(sv.letters) != tc.letters || sv.upper != tc.upper {
			t.Errorf("%q: letters=%q upper=%d, want %q %d", tc.s, sv.letters, sv.upper, tc.letters, tc.upper)
		}
	}
	rng := rand.New(rand.NewSource(18))
	for trial := 0; trial < 200; trial++ {
		s := randomString(rng, rng.Intn(31), 1+rng.Intn(5))
		if sv := newSolver(s); sv.upper < allCutsLCubS(s) {
			t.Fatalf("s=%q: upper bound %d is below the answer", s, sv.upper)
		}
	}
}

// The per-cut bound must never be below the true LCS3 of that cut.
func TestCutBound(t *testing.T) {
	s := "aabbaabbaabb"
	sv := newSolver(s)
	if got := sv.cutBound(4, 8); got != 4 { // aabb | aabb | aabb
		t.Errorf("cutBound(4, 8) = %d, want 4", got)
	}
	if got := sv.cutBound(2, 4); got != 0 { // aa | bb | aabbaabb
		t.Errorf("cutBound(2, 4) = %d, want 0", got)
	}
	rng := rand.New(rand.NewSource(19))
	checked := 0
	for trial := 0; trial < 60; trial++ {
		s := randomString(rng, rng.Intn(25), 1+rng.Intn(5))
		sv := newSolver(s)
		for i := 0; i <= len(s); i++ {
			for j := i; j <= len(s); j++ {
				if b, l := sv.cutBound(i, j), lcs3Len(s[:i], s[i:j], s[j:]); b < l {
					t.Fatalf("s=%q cut (%d,%d): bound %d < LCS3 %d", s, i, j, b, l)
				}
				checked++
			}
		}
	}
	t.Logf("bound >= LCS3 on %d cuts", checked)
}

// Cuts come out sorted by bound, and far fewer cuts are solved than exist.
func TestOrderedCuts(t *testing.T) {
	rng := rand.New(rand.NewSource(20))
	s := randomString(rng, 60, 4)
	sv := newSolver(s)
	cuts := sv.candidateCuts()
	for q := 1; q < len(cuts); q++ {
		if cuts[q-1].bound < cuts[q].bound {
			t.Fatalf("cuts not sorted at %d", q)
		}
	}
	best, _, _ := sv.search()
	if want := allCutsLCubS(s); best != want {
		t.Fatalf("got %d, want %d", best, want)
	}
	all := (len(s) + 1) * (len(s) + 2) / 2
	t.Logf("n=60: %d cut pairs in total, %d canonical, %d actually solved", all, len(cuts), sv.cutsTried)
}

// next[x][p] must be the first position >= p that holds letters[x].
func TestNextTable(t *testing.T) {
	rng := rand.New(rand.NewSource(21))
	for trial := 0; trial < 100; trial++ {
		s := randomString(rng, rng.Intn(30), 1+rng.Intn(4))
		sv := newSolver(s)
		for x, ch := range sv.letters {
			for p := 0; p <= len(s); p++ {
				want := len(s)
				if q := strings.IndexByte(s[p:], ch); q >= 0 {
					want = p + q
				}
				if got := int(sv.next[x][p]); got != want {
					t.Fatalf("s=%q letter %q p=%d: next=%d, want %d", s, ch, p, got, want)
				}
			}
		}
	}
}

// The longest path in the match graph must equal the LCS3 table value
// for every cut pair.
func TestGraphMatchesTable(t *testing.T) {
	rng := rand.New(rand.NewSource(22))
	checked := 0
	for trial := 0; trial < 80; trial++ {
		s := randomString(rng, rng.Intn(25), 1+rng.Intn(5))
		sv := newSolver(s)
		for i := 0; i <= len(s); i++ {
			for j := i; j <= len(s); j++ {
				want := lcs3Len(s[:i], s[i:j], s[j:])
				if got := sv.solveCut(i, j, 0); got != want {
					t.Fatalf("s=%q cut (%d,%d): graph %d, table %d", s, i, j, got, want)
				}
				checked++
			}
		}
	}
	t.Logf("graph == table on %d cuts", checked)
}

// How much work the graph saves: compare with the baseline's cell count.
func TestGraphWork(t *testing.T) {
	rng := rand.New(rand.NewSource(23))
	for _, sigma := range []int{2, 4, 26} {
		s := randomString(rng, 90, sigma)
		x, _, _, sv := solve(s)
		_ = x
		var cells int64 // baseline: sum of |A||B||C| over all cut pairs
		for i := 0; i <= len(s); i++ {
			for j := i; j <= len(s); j++ {
				cells += int64(i) * int64(j-i) * int64(len(s)-j)
			}
		}
		t.Logf("n=90 sigma=%2d: |X|=%2d, %d cuts solved, %d graph nodes, %d edges (baseline: %d DP cells)",
			sigma, len(x), sv.cutsTried, sv.nodes, sv.work, cells)
	}
}

// With a target T: exact whenever the true value is >= T, and never
// more than the true value otherwise.
func TestTargetPruning(t *testing.T) {
	rng := rand.New(rand.NewSource(24))
	var nodesFull, nodesPruned int64
	for trial := 0; trial < 60; trial++ {
		s := randomString(rng, 10+rng.Intn(20), 1+rng.Intn(4))
		sv := newSolver(s)
		for i := 1; i < len(s); i++ {
			for j := i + 1; j < len(s); j++ {
				want := lcs3Len(s[:i], s[i:j], s[j:])
				before := sv.nodes
				sv.solveCut(i, j, 0)
				nodesFull += sv.nodes - before
				before = sv.nodes
				sv.solveCut(i, j, want+1) // "is there anything better than want?"
				nodesPruned += sv.nodes - before
				for _, target := range []int{1, want, want + 1} {
					got := sv.solveCut(i, j, target)
					if got > want || (want >= target && got != want) {
						t.Fatalf("s=%q cut (%d,%d) target %d: got %d, true %d", s, i, j, target, got, want)
					}
				}
			}
		}
	}
	t.Logf("graph nodes visited without a target: %d, with target = true value + 1: %d", nodesFull, nodesPruned)
}

