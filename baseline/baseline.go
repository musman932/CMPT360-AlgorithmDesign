// Baseline algorithm for the Longest Cubic Subsequence (LCubS) problem.
//
// Idea: a cubic subsequence X·X·X of S can always be split by two cut
// points i <= j so that each copy of X lies in one of the three pieces
// S[:i], S[i:j], S[j:]. So we try every cut pair and take the longest
// common subsequence of the three pieces (LCS3).
//
// Time: O(n^5). The cut loop is O(n^2) and each LCS3 call is O(n^3).
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// lcs3Len returns the length of the longest common subsequence of a, b and c.
//
// L[i][j][k] is the LCS3 length of the prefixes a[:i], b[:j], c[:k].
//
//	L[i][j][k] = 0                                     if i, j or k is 0
//	           = L[i-1][j-1][k-1] + 1                  if a[i-1] == b[j-1] == c[k-1]
//	           = max(L[i-1][j][k], L[i][j-1][k], L[i][j][k-1])   otherwise
//
// Time and space: O(|a| * |b| * |c|).
func lcs3Len(a, b, c string) int {
	n1, n2, n3 := len(a), len(b), len(c)

	L := make([][][]int, n1+1)
	for i := range L {
		L[i] = make([][]int, n2+1)
		for j := range L[i] {
			L[i][j] = make([]int, n3+1)
		}
	}

	for i := 1; i <= n1; i++ {
		for j := 1; j <= n2; j++ {
			for k := 1; k <= n3; k++ {
				if a[i-1] == b[j-1] && b[j-1] == c[k-1] {
					L[i][j][k] = L[i-1][j-1][k-1] + 1
				} else {
					L[i][j][k] = max(L[i-1][j][k], L[i][j-1][k], L[i][j][k-1])
				}
			}
		}
	}
	return L[n1][n2][n3]
}

// lcubs returns |X| for a longest cubic subsequence X·X·X of s,
// together with the cut pair (i, j) that achieves it.
func lcubs(s string) (best, bestI, bestJ int) {
	n := len(s)
	for i := 0; i <= n; i++ {
		for j := i; j <= n; j++ {
			if l := lcs3Len(s[:i], s[i:j], s[j:]); l > best {
				best, bestI, bestJ = l, i, j
			}
		}
	}
	return best, bestI, bestJ
}

// readInput takes the string from the first argument, or from the
// first line of stdin if no argument is given.
func readInput() string {
	if len(os.Args) > 1 {
		return os.Args[1]
	}
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.TrimSpace(line)
}

func main() {
	s := readInput()
	x, i, j := lcubs(s)
	fmt.Printf("input:  %s (n=%d)\n", s, len(s))
	fmt.Printf("cuts:   i=%d, j=%d\n", i, j)
	fmt.Printf("|X| = %d, cube length = %d\n", x, 3*x)
}

