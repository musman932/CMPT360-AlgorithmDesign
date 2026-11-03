package main

import (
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

