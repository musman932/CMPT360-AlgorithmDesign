package main

import "testing"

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
