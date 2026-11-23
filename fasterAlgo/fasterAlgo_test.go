package main

import (
	"math/rand"
	"strings"
	"testing"
	"time"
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

// plantedString hides a cube X·X·X with |X| = k among n - 3k random letters.
func plantedString(rng *rand.Rand, n, sigma, k int) string {
	x := randomString(rng, k, sigma)
	s := []byte(x + x + x)
	for len(s) < n {
		p := rng.Intn(len(s) + 1)
		s = append(s, 0)
		copy(s[p+1:], s[p:])
		s[p] = byte('a' + rng.Intn(sigma))
	}
	return string(s)
}

// boundedString has n/t different letters, each exactly t times, shuffled.
func boundedString(rng *rand.Rand, n, t int) string {
	var s []byte
	for c := 0; c < n/t; c++ {
		for q := 0; q < t; q++ {
			s = append(s, byte('!'+c))
		}
	}
	rng.Shuffle(len(s), func(x, y int) { s[x], s[y] = s[y], s[x] })
	return string(s)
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
		x, _, _, _ := solve(s, options{})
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
		x, _, _, _ := solve(s, options{})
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
		x, _, _, _ := solve(s, options{})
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
		sv := newSolver(s, options{})
		if string(sv.letters) != tc.letters || sv.upper != tc.upper {
			t.Errorf("%q: letters=%q upper=%d, want %q %d", tc.s, sv.letters, sv.upper, tc.letters, tc.upper)
		}
	}
	rng := rand.New(rand.NewSource(18))
	for trial := 0; trial < 200; trial++ {
		s := randomString(rng, rng.Intn(31), 1+rng.Intn(5))
		if sv := newSolver(s, options{}); sv.upper < allCutsLCubS(s) {
			t.Fatalf("s=%q: upper bound %d is below the answer", s, sv.upper)
		}
	}
}

// The per-cut bound must never be below the true LCS3 of that cut.
func TestCutBound(t *testing.T) {
	s := "aabbaabbaabb"
	sv := newSolver(s, options{})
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
		sv := newSolver(s, options{})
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
	sv := newSolver(s, options{})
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
		sv := newSolver(s, options{})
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
		sv := newSolver(s, options{})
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
		x, _, _, sv := solve(s, options{})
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
		sv := newSolver(s, options{})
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

// Planted cubes and bounded-occurrence strings, against all cuts.
func TestStructuredInputs(t *testing.T) {
	rng := rand.New(rand.NewSource(25))
	const trials = 300
	for trial := 0; trial < trials; trial++ {
		n := rng.Intn(46)
		var s string
		if trial%2 == 0 {
			s = plantedString(rng, n, 1+rng.Intn(4), rng.Intn(n/3+1))
		} else {
			s = boundedString(rng, n, 3+rng.Intn(4))
		}
		want := allCutsLCubS(s)
		x, _, _, _ := solve(s, options{})
		if len(x) != want || !isSubsequence(strings.Repeat(x, 3), s) {
			t.Fatalf("s=%q: got %q, want length %d", s, x, want)
		}
	}
	t.Logf("matched all cuts on %d planted / bounded strings (n <= 45)", trials)
}

// Near-cubes far beyond the baseline's reach: a cube with |X| = 300 and
// d extra letters. The answer must be at least 300.
func TestNearCubes(t *testing.T) {
	rng := rand.New(rand.NewSource(26))
	for _, d := range []int{0, 3, 12, 30} {
		s := plantedString(rng, 900+d, 4, 300)
		best, _, _ := newSolver(s, options{}).search()
		if best < 300 {
			t.Fatalf("d=%d: got %d, want >= 300", d, best)
		}
		t.Logf("n=%d (d=%d): |X|=%d", len(s), d, best)
	}
}

// Reconstruction by walking the graph: X·X·X must be a subsequence even
// for strings where the baseline's O(n^3) traceback table would not fit
// in memory (n = 3000 would need about a billion entries).
func TestReconstructLarge(t *testing.T) {
	rng := rand.New(rand.NewSource(27))
	for _, d := range []int{0, 15} {
		s := plantedString(rng, 3000+d, 4, 1000)
		x, i, j, sv := solve(s, options{})
		if len(x) < 1000 || !isSubsequence(strings.Repeat(x, 3), s) {
			t.Fatalf("d=%d: bad reconstruction, |X|=%d", d, len(x))
		}
		t.Logf("n=%d: |X|=%d at cuts (%d,%d), %d graph nodes", len(s), len(x), i, j, sv.nodes)
	}
}

// Every combination of switched-off ideas must still be exact.
func TestAblationFlagsAgree(t *testing.T) {
	variants := []options{
		{noCanonical: true}, {noBound: true}, {noGraph: true}, {noPrune: true},
		{noPairwise: true}, {noGraph: true, noPrune: true}, {noBound: true, noPrune: true},
		{noBound: true, noPairwise: true}, {noGraph: true, noPairwise: true},
		{noCanonical: true, noBound: true, noGraph: true, noPrune: true, noPairwise: true},
	}
	rng := rand.New(rand.NewSource(28))
	const trials = 300
	for trial := 0; trial < trials; trial++ {
		n := rng.Intn(41)
		var s string
		switch trial % 3 {
		case 0:
			s = randomString(rng, n, 1+rng.Intn(6))
		case 1:
			s = plantedString(rng, n, 1+rng.Intn(4), rng.Intn(n/3+1))
		default:
			s = boundedString(rng, n, 3+rng.Intn(4))
		}
		want := allCutsLCubS(s)
		for _, o := range variants {
			x, _, _, _ := solve(s, o)
			if len(x) != want || !isSubsequence(strings.Repeat(x, 3), s) {
				t.Fatalf("%+v s=%q: got %q, want length %d", o, s, x, want)
			}
		}
	}
	t.Logf("all %d variants matched on %d strings", len(variants), trials)
}

// pairLCS is a plain 2-string LCS, used to check the pairwise tables.
func pairLCS(a, b string) int {
	prev, cur := make([]int, len(b)+1), make([]int, len(b)+1)
	for x := 1; x <= len(a); x++ {
		for y := 1; y <= len(b); y++ {
			if a[x-1] == b[y-1] {
				cur[y] = prev[y-1] + 1
			} else {
				cur[y] = max(prev[y], cur[y-1])
			}
		}
		prev, cur = cur, prev
	}
	return prev[len(b)]
}

// The pairwise bound must lie between LCS3 and the plain pairwise LCS.
func TestPairBound(t *testing.T) {
	s := "aabbaabbaabb"
	sv := newSolver(s, options{})
	if got := sv.pairBound(4, 8); got != 4 { // aabb | aabb | aabb
		t.Errorf("pairBound(4, 8) = %d, want 4", got)
	}
	rng := rand.New(rand.NewSource(29))
	checked, tighter := 0, 0
	for trial := 0; trial < 80; trial++ {
		s := randomString(rng, rng.Intn(30), 1+rng.Intn(5))
		sv := newSolver(s, options{})
		for i := 0; i <= len(s); i++ {
			for j := i; j <= len(s); j++ {
				b := sv.pairBound(i, j)
				a, bb, c := s[:i], s[i:j], s[j:]
				plain := min(pairLCS(a, bb), pairLCS(a, c), pairLCS(bb, c))
				if l := lcs3Len(a, bb, c); b < l || b > plain {
					t.Fatalf("s=%q cut (%d,%d): bound %d, LCS3 %d, plain pairwise %d", s, i, j, b, l, plain)
				}
				if b < sv.cutBound(i, j) {
					tighter++
				}
				checked++
			}
		}
	}
	t.Logf("LCS3 <= pairwise bound on %d cuts; tighter than the letter-count bound on %d", checked, tighter)
}

// With the pairwise bound on, the answer must still be optimal.
func TestPairwiseExact(t *testing.T) {
	rng := rand.New(rand.NewSource(30))
	const trials = 300
	for trial := 0; trial < trials; trial++ {
		n := rng.Intn(46)
		var s string
		switch trial % 3 {
		case 0:
			s = randomString(rng, n, 1+rng.Intn(6))
		case 1:
			s = plantedString(rng, n, 1+rng.Intn(4), rng.Intn(n/3+1))
		default:
			s = boundedString(rng, n, 3+rng.Intn(4))
		}
		want := allCutsLCubS(s)
		x, _, _, _ := solve(s, options{})
		if len(x) != want || !isSubsequence(strings.Repeat(x, 3), s) {
			t.Fatalf("s=%q: got %q, want length %d", s, x, want)
		}
	}
	t.Logf("matched all cuts on %d strings with the pairwise bound on", trials)
}

// Time with and without the pairwise bound on two kinds of input.
func TestPairwiseEffect(t *testing.T) {
	inputs := []struct {
		name string
		s    string
	}{
		{"random n=150 sigma=4", randomString(rand.New(rand.NewSource(31)), 150, 4)},
		{"bounded n=270 t=3   ", boundedString(rand.New(rand.NewSource(32)), 270, 3)},
	}
	for _, in := range inputs {
		for _, off := range []bool{true, false} {
			start := time.Now()
			x, _, _, sv := solve(in.s, options{noPairwise: off})
			t.Logf("%s pairwise off=%-5v |X|=%2d  %4d cuts solved  %6d skipped  %9d LCS cells  %v",
				in.name, off, len(x), sv.cutsTried, sv.pwSkips, sv.pwCells, time.Since(start).Round(time.Microsecond))
		}
	}
}
