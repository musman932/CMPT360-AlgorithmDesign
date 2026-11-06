package main

import (
	"math/rand"
	"strings"
	"testing"
)

// Hand-checked LCS3 cases.
func TestLCS3(t *testing.T) {
	tests := []struct {
		a, b, c string
		want    int
	}{
		{"abc", "abc", "abc", 3},
		{"abc", "bca", "cab", 1},
		{"ab", "ba", "ab", 1},
		{"", "abc", "abc", 0},
		{"abc", "", "abc", 0},
		{"abc", "abc", "", 0},
		{"aaa", "aa", "a", 1},
		{"abcd", "xyz", "abcd", 0},
		{"atcg", "tatgc", "atgca", 3}, // handout example split at the optimal cuts
	}
	for _, tc := range tests {
		if got := lcs3Len(tc.a, tc.b, tc.c); got != tc.want {
			t.Errorf("lcs3Len(%q, %q, %q) = %d, want %d", tc.a, tc.b, tc.c, got, tc.want)
		}
	}
}

// Known optimal |X| values, checked against a brute-force search.
var lcubsCases = []struct {
	s    string
	want int
}{
	{"", 0},
	{"a", 0},
	{"abc", 0},
	{"aaa", 1},
	{"abab", 0},
	{"ababab", 2},
	{"aaaaaaa", 2},
	{"abcabcabc", 3},
	{"aabbaabbaabb", 4},
	{"atcgtatgcatgca", 3}, // handout example: atg·atg·atg
}

func TestLCubS(t *testing.T) {
	for _, tc := range lcubsCases {
		if got, _, _ := lcubs(tc.s); got != tc.want {
			t.Errorf("lcubs(%q) = %d, want %d", tc.s, got, tc.want)
		}
	}
}

// isSubsequence reports whether t can be obtained from s by deleting characters.
func isSubsequence(t, s string) bool {
	p := 0
	for i := 0; i < len(s) && p < len(t); i++ {
		if s[i] == t[p] {
			p++
		}
	}
	return p == len(t)
}

// The reconstructed X must have the optimal length, and X·X·X must
// really be a subsequence of s.
func TestSolveReconstruction(t *testing.T) {
	for _, tc := range lcubsCases {
		x, _, _ := solve(tc.s)
		if len(x) != tc.want {
			t.Errorf("solve(%q): |X| = %d, want %d", tc.s, len(x), tc.want)
		}
		if cube := strings.Repeat(x, 3); !isSubsequence(cube, tc.s) {
			t.Errorf("solve(%q): %q is not a subsequence", tc.s, cube)
		}
	}
}

// bruteLCubS returns the optimal |X| by checking every subsequence of s
// (2^n of them). Only usable for small n; used to validate the baseline.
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

// randomString returns a string of length n over the first sigma letters.
func randomString(rng *rand.Rand, n, sigma int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte('a' + rng.Intn(sigma))
	}
	return string(b)
}

// Compare the baseline against brute force on many random small strings.
func TestAgainstBrute(t *testing.T) {
	rng := rand.New(rand.NewSource(360))
	const trials = 300
	for trial := 0; trial < trials; trial++ {
		n := rng.Intn(15)        // 0..14
		sigma := 2 + rng.Intn(2) // 2 or 3
		s := randomString(rng, n, sigma)

		want := bruteLCubS(s)
		x, _, _ := solve(s)
		if len(x) != want {
			t.Fatalf("s=%q: baseline |X|=%d, brute force |X|=%d", s, len(x), want)
		}
		if !isSubsequence(strings.Repeat(x, 3), s) {
			t.Fatalf("s=%q: reconstructed %q·%q·%q is not a subsequence", s, x, x, x)
		}
	}
	t.Logf("baseline matched brute force on %d random strings (n <= 14)", trials)
}

// The memory-saving lcs3Len (two layers) must agree with the full
// 3D table on random inputs, including empty strings.
func TestRollingMatchesFullTable(t *testing.T) {
	rng := rand.New(rand.NewSource(9))
	for trial := 0; trial < 500; trial++ {
		a := randomString(rng, rng.Intn(12), 3)
		b := randomString(rng, rng.Intn(12), 3)
		c := randomString(rng, rng.Intn(12), 3)
		want := lcs3Table(a, b, c)[len(a)][len(b)][len(c)]
		if got := lcs3Len(a, b, c); got != want {
			t.Fatalf("lcs3Len(%q, %q, %q) = %d, full table says %d", a, b, c, got, want)
		}
	}
}

// dpCells(n) must equal the closed form C(n+2, 5) used in the report.
func TestDPCellsClosedForm(t *testing.T) {
	for n := 0; n <= 60; n++ {
		m := int64(n + 2)
		want := m * (m - 1) * (m - 2) * (m - 3) * (m - 4) / 120
		if got := dpCells(n); got != want {
			t.Fatalf("dpCells(%d) = %d, want C(%d,5) = %d", n, got, n+2, want)
		}
	}
}

