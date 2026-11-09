package main

import (
	"math/rand"
	"strings"
	"testing"
)

// allCutsLCubS is the baseline's unrestricted cut loop, kept here as a
// reference to check that skipping cuts never loses the optimum.
func allCutsLCubS(s string) int {
	best, n := 0, len(s)
	for i := 0; i <= n; i++ {
		for j := i; j <= n; j++ {
			best = max(best, lcs3Len(s[:i], s[i:j], s[j:]))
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
		x, _, _ := solve(tc.s)
		if len(x) != tc.want {
			t.Errorf("solve(%q): |X| = %d, want %d", tc.s, len(x), tc.want)
		}
	}
}

// Restricted cuts must give the same answer as trying every cut.
func TestMatchesAllCuts(t *testing.T) {
	rng := rand.New(rand.NewSource(16))
	const trials = 200
	for trial := 0; trial < trials; trial++ {
		n := rng.Intn(31) // 0..30
		sigma := 2 + rng.Intn(3)
		s := randomString(rng, n, sigma)

		want := allCutsLCubS(s)
		x, _, _ := solve(s)
		if len(x) != want {
			t.Fatalf("s=%q: fasterAlgo |X|=%d, all cuts |X|=%d", s, len(x), want)
		}
		if !isSubsequence(strings.Repeat(x, 3), s) {
			t.Fatalf("s=%q: %q·%q·%q is not a subsequence", s, x, x, x)
		}
	}
	t.Logf("restricted cuts matched all cuts on %d random strings (n <= 30)", trials)
}

