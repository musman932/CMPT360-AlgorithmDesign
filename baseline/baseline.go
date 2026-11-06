// Baseline algorithm for the Longest Cubic Subsequence (LCubS) problem.
//
// Idea: a cubic subsequence X·X·X of S can always be split by two cut
// points i <= j so that each copy of X lies in one of the three pieces
// S[:i], S[i:j], S[j:]. So we try every cut pair and take the longest
// common subsequence of the three pieces (LCS3).
//
// Time: O(n^5). The cut loop is O(n^2) and each LCS3 call is O(n^3).
// Space: O(n^2) for the length computation, plus one O(n^3) table to
// recover X for the best cut.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"
)

// lcs3Len returns the length of the longest common subsequence of a, b and c.
//
// L[i][j][k] is the LCS3 length of the prefixes a[:i], b[:j], c[:k].
//
//	L[i][j][k] = 0                                     if i, j or k is 0
//	           = L[i-1][j-1][k-1] + 1                  if a[i-1] == b[j-1] == c[k-1]
//	           = max(L[i-1][j][k], L[i][j-1][k], L[i][j][k-1])   otherwise
//
// Layer i of the table only depends on layer i-1, so we keep just two
// 2D layers (prev = L[i-1], cur = L[i]), each stored as a flat slice
// indexed by j*(n3+1) + k.
//
// Time: O(|a| * |b| * |c|). Space: O(|b| * |c|).
func lcs3Len(a, b, c string) int {
	n1, n2, n3 := len(a), len(b), len(c)
	w := n3 + 1 // row width of a layer

	prev := make([]int, (n2+1)*w)
	cur := make([]int, (n2+1)*w)

	for i := 1; i <= n1; i++ {
		for j := 1; j <= n2; j++ {
			for k := 1; k <= n3; k++ {
				if a[i-1] == b[j-1] && b[j-1] == c[k-1] {
					cur[j*w+k] = prev[(j-1)*w+k-1] + 1
				} else {
					cur[j*w+k] = max(prev[j*w+k], cur[(j-1)*w+k], cur[j*w+k-1])
				}
			}
		}
		prev, cur = cur, prev
	}
	// After the last swap, prev holds layer n1.
	return prev[n2*w+n3]
}

// lcs3Table fills and returns the full LCS3 table for a, b and c,
// using the same recurrence as lcs3Len.
func lcs3Table(a, b, c string) [][][]int {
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
	return L
}

// traceback walks the LCS3 table back from L[|a|][|b|][|c|] and
// returns one longest common subsequence of a, b and c.
func traceback(L [][][]int, a, b, c string) string {
	i, j, k := len(a), len(b), len(c)
	out := make([]byte, L[i][j][k])
	pos := len(out) - 1

	for i > 0 && j > 0 && k > 0 {
		switch {
		case a[i-1] == b[j-1] && b[j-1] == c[k-1]:
			// A matching triple: this character ends the LCS.
			out[pos] = a[i-1]
			pos--
			i, j, k = i-1, j-1, k-1
		case L[i-1][j][k] == L[i][j][k]:
			i--
		case L[i][j-1][k] == L[i][j][k]:
			j--
		default:
			k--
		}
	}
	return string(out)
}

// solve returns a longest block X (so X·X·X is a longest cubic
// subsequence of s) and the cut pair (i, j) it was found at.
// Lengths are found for every cut with lcs3Len; the full table is
// built only once, for the best cut, to recover X.
func solve(s string) (x string, i, j int) {
	best, i, j := lcubs(s)
	if best == 0 {
		return "", i, j
	}
	a, b, c := s[:i], s[i:j], s[j:]
	return traceback(lcs3Table(a, b, c), a, b, c), i, j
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

// dpCells returns how many times the innermost LCS3 loop body runs
// over all cut pairs: the sum of |A|*|B|*|C| over 0 <= i <= j <= n.
// This equals C(n+2, 5), roughly n^5 / 120.
func dpCells(n int) int64 {
	var total int64
	for i := 0; i <= n; i++ {
		for j := i; j <= n; j++ {
			total += int64(i) * int64(j-i) * int64(n-j)
		}
	}
	return total
}

// readInput takes the string from the first non-flag argument, or
// from the first line of stdin if there is none.
func readInput() string {
	if flag.NArg() > 0 {
		return flag.Arg(0)
	}
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.TrimSpace(line)
}

func main() {
	csv := flag.Bool("csv", false, "print one CSV row: n,x_len,time_ms,dp_cells,heap_mb")
	flag.Parse()
	s := readInput()

	start := time.Now()
	x, i, j := solve(s)
	elapsed := time.Since(start)

	if *csv {
		// HeapSys never shrinks, so it is a good proxy for peak heap use.
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		fmt.Printf("%d,%d,%.3f,%d,%.2f\n", len(s), len(x),
			float64(elapsed.Microseconds())/1000, dpCells(len(s)),
			float64(m.HeapSys)/(1<<20))
		return
	}

	fmt.Printf("input:  %s (n=%d)\n", s, len(s))
	fmt.Printf("cuts:   i=%d, j=%d  ->  %q | %q | %q\n", i, j, s[:i], s[i:j], s[j:])
	fmt.Printf("X:      %q (|X| = %d)\n", x, len(x))
	fmt.Printf("cube:   %s (length %d)\n", strings.Join([]string{x, x, x}, "·"), 3*len(x))
	fmt.Printf("time:   %v\n", elapsed)
}

