// Faster algorithm for the Longest Cubic Subsequence (LCubS) problem.
//
// Like the baseline, it cuts s into three pieces A | B | C and looks for
// the longest string X that is a subsequence of all three. It is exact,
// but avoids most of the baseline's work:
//
//  1. Canonical cuts. Cut right after the last letter of the first copy
//     of X (i = p_k + 1) and right after the last letter of the second
//     copy (j = p_2k + 1). Then s[i-1] == s[j-1] (both are the last letter
//     of X), and that letter appears again after j, in the third copy.
//     Only such cut pairs are tried.
//  2. Upper bounds. A letter that appears c times in s can be used at
//     most c/3 times in X, so |X| <= sum of c/3 over all letters. For one cut, a letter
//     can be used at most min(count in A, count in B, count in C) times.
//     Cuts are tried in decreasing order of this bound, and the search
//     stops as soon as the bound cannot beat the best answer found.
//  3. Match graph. For one cut, a node is a triple of positions
//     (pa, pb, pc), one in each piece. For every letter there is one edge:
//     jump to just after the NEXT occurrence of that letter in all three
//     pieces. The longest path from (0, i, j) is the LCS of the three
//     pieces. It is found by depth-first search with memoisation, so only
//     nodes that can actually be reached are ever looked at.
//  4. Target pruning. When looking for an answer of length >= T, a node
//     is skipped if (letters that fit before it) + (letters that fit
//     after it) < T. T starts at the global upper bound and the gap to it
//     is doubled until an answer is found.
//  5. Pairwise-LCS bound. X is a common subsequence of every PAIR of
//     pieces, so |X| <= min(LCS(A,B), LCS(A,C), LCS(B,C)). Unlike the
//     letter counts, this bound sees the ORDER of the letters. A cut whose
//     pairwise bound is below the target is skipped without a graph search.
//     Rows of the bound are only built while the work spent on them is no
//     more than the work spent on the graph search.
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

// options switch the ideas off one at a time (for the ablation experiment).
type options struct {
	noCanonical bool // try every cut pair with three non-empty pieces
	noBound     bool // do not sort cuts by the letter-count bound
	noGraph     bool // solve each cut with the LCS3 table instead of the graph
	noPrune     bool // no target pruning and no target doubling
	noPairwise  bool // do not use the pairwise-LCS bound
}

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
//
// From commit 23 on, cuts are solved on the match graph instead. This
// function is only used when the graph is switched off (-no-graph).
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

// solver holds the tables that are built once for the input string.
type solver struct {
	s   string
	n   int
	opt options

	letters []byte    // letters that occur at least 3 times in s
	index   [256]int  // index[ch] = position of ch in letters, or -1
	pre     [][]int   // pre[x][p]  = occurrences of letters[x] in s[:p]
	next    [][]int32 // next[x][p] = first position >= p holding letters[x], or n
	upper   int       // global upper bound on |X|: sum of count/3

	// State of the cut currently being solved.
	i, j   int
	target int // only answers of length >= target matter
	memo   map[uint64]int32

	// Pairwise-LCS tables, filled lazily: one row or column at a time, the
	// first time a cut needs it. Each one is a plain 2-string LCS DP.
	//   acCol[j][i] = LCS(s[:i], s[j:])     (all i <= j, for one j)
	//   abRow[i][m] = LCS(s[:i], s[i:i+m])  (all m, for one i)
	//   bcCol[j][m] = LCS(s[j-m:j], s[j:])  (all m, for one j)
	acCol, abRow, bcCol [][]int32

	// Counters for the experiments.
	pwCells   int64 // pairwise-LCS DP cells filled
	pwSkips   int64 // cuts skipped by the pairwise bound
	cutsTried int64
	nodes     int64 // match-graph nodes visited
	work      int64 // DP cells filled or graph edges examined
	stages    int
}

func newSolver(s string, opt options) *solver {
	sv := &solver{s: s, n: len(s), opt: opt, memo: map[uint64]int32{}}
	n := sv.n

	var count [256]int
	for p := 0; p < n; p++ {
		count[s[p]]++
	}
	for ch := 0; ch < 256; ch++ {
		sv.index[ch] = -1
		if count[ch] >= 3 { // a letter with fewer than 3 copies cannot be in X
			sv.index[ch] = len(sv.letters)
			sv.letters = append(sv.letters, byte(ch))
			sv.upper += count[ch] / 3
		}
	}

	sv.pre = make([][]int, len(sv.letters))
	sv.next = make([][]int32, len(sv.letters))
	for x, ch := range sv.letters {
		sv.pre[x] = make([]int, n+1)
		for p := 0; p < n; p++ {
			sv.pre[x][p+1] = sv.pre[x][p]
			if s[p] == ch {
				sv.pre[x][p+1]++
			}
		}
		// Fill next[x] from right to left.
		sv.next[x] = make([]int32, n+2)
		sv.next[x][n], sv.next[x][n+1] = int32(n), int32(n)
		for p := n - 1; p >= 0; p-- {
			sv.next[x][p] = sv.next[x][p+1]
			if s[p] == ch {
				sv.next[x][p] = int32(p)
			}
		}
	}
	return sv
}

// cutBound is an upper bound on LCS3(s[:i], s[i:j], s[j:]): each letter
// can be used at most as often as it appears in its scarcest piece.
func (sv *solver) cutBound(i, j int) int {
	bound := 0
	for x := range sv.letters {
		p := sv.pre[x]
		bound += min(p[i], p[j]-p[i], p[sv.n]-p[j])
	}
	return bound
}

// same reports whether positions p and q hold the same letter, counting
// only letters that can be in X (at least 3 copies). This makes the
// pairwise bound a little tighter than a plain LCS.
func (sv *solver) same(p, q int) bool {
	return sv.s[p] == sv.s[q] && sv.index[sv.s[p]] >= 0
}

// lcsLastRow runs the textbook 2-string LCS DP with rows a[0..la) and
// columns b(1..lb), and returns its last row: entry m is the LCS of all of
// a with the first m letters of b. a(r) and b(m) give positions in s.
func (sv *solver) lcsLastRow(la, lb int, a, b func(int) int) []int32 {
	prev, cur := make([]int32, lb+1), make([]int32, lb+1)
	for r := 0; r < la; r++ {
		for m := 1; m <= lb; m++ {
			if sv.same(a(r), b(m)) {
				cur[m] = prev[m-1] + 1
			} else {
				cur[m] = max(prev[m], cur[m-1])
			}
		}
		prev, cur = cur, prev
	}
	sv.pwCells += int64(la) * int64(lb)
	return prev
}

// pairBound returns min(LCS(A,B), LCS(A,C), LCS(B,C)) for cut (i, j),
// an upper bound on LCS3(A, B, C). Rows are built on first use and reused
// by every later cut with the same i or j.
func (sv *solver) pairBound(i, j int) int {
	n := sv.n
	if sv.abRow == nil {
		sv.acCol = make([][]int32, n+1)
		sv.abRow = make([][]int32, n+1)
		sv.bcCol = make([][]int32, n+1)
	}
	if sv.acCol[j] == nil { // rows: s[j:], columns: prefixes of s
		sv.acCol[j] = sv.lcsLastRow(n-j, j,
			func(r int) int { return j + r }, func(m int) int { return m - 1 })
	}
	if sv.abRow[i] == nil { // rows: s[:i], columns: prefixes of s[i:]
		sv.abRow[i] = sv.lcsLastRow(i, n-i,
			func(r int) int { return r }, func(m int) int { return i + m - 1 })
	}
	if sv.bcCol[j] == nil { // s[j:] and s[:j] both read backwards
		sv.bcCol[j] = sv.lcsLastRow(n-j, j,
			func(r int) int { return n - 1 - r }, func(m int) int { return j - m })
	}
	return int(min(sv.acCol[j][i], sv.abRow[i][j-i], sv.bcCol[j][j-i]))
}

type cut struct{ i, j, bound int }

// candidateCuts lists the cut pairs worth trying, best bound first.
func (sv *solver) candidateCuts() []cut {
	s, n := sv.s, sv.n
	var cuts []cut
	for i := 1; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if !sv.opt.noCanonical {
				// Both cuts sit right after the same letter (the last
				// letter of X), and that letter must appear again in C.
				x := sv.index[s[i-1]]
				if s[i-1] != s[j-1] || x < 0 || sv.pre[x][n] == sv.pre[x][j] {
					continue
				}
			}
			if b := sv.cutBound(i, j); b > 0 {
				cuts = append(cuts, cut{i, j, b})
			}
		}
	}
	if sv.opt.noBound {
		return cuts
	}
	// Sort by bound, largest first. Bounds are small integers (at most
	// upper), so one pass that drops each cut into its bucket is enough.
	buckets := make([][]cut, sv.upper+1)
	for _, c := range cuts {
		buckets[c.bound] = append(buckets[c.bound], c)
	}
	cuts = cuts[:0]
	for b := sv.upper; b >= 1; b-- {
		cuts = append(cuts, buckets[b]...)
	}
	return cuts
}

// longest returns the length of the longest path in the match graph that
// starts at node (pa, pb, pc) of the current cut: the longest string that
// is a subsequence of s[pa:i], s[pb:j] and s[pc:n].
func (sv *solver) longest(pa, pb, pc int) int32 {
	// Target pruning: at most `before` letters fit in front of this node
	// and at most `after` letters behind it, in any path through it.
	before := min(pa, pb-sv.i, pc-sv.j)
	after := min(sv.i-pa, sv.j-pb, sv.n-pc)
	if before+after < sv.target {
		return 0
	}
	key := uint64(pa)<<42 | uint64(pb)<<21 | uint64(pc) // the triple packed into one number
	if v, ok := sv.memo[key]; ok {
		return v
	}
	var best int32
	for x := range sv.letters {
		// Greedy edge: the earliest next copy of this letter in each piece.
		na := int(sv.next[x][pa])
		if na >= sv.i {
			continue
		}
		nb := int(sv.next[x][pb])
		if nb >= sv.j {
			continue
		}
		nc := int(sv.next[x][pc])
		if nc >= sv.n {
			continue
		}
		if v := 1 + sv.longest(na+1, nb+1, nc+1); v > best {
			best = v
		}
	}
	sv.nodes++
	sv.work += int64(len(sv.letters))
	sv.memo[key] = best
	return best
}

// solveCut returns LCS3(s[:i], s[i:j], s[j:]) whenever that value is at
// least target. (If it is smaller, the returned value may be too small,
// which is fine: such a cut cannot improve the answer.)
func (sv *solver) solveCut(i, j, target int) int {
	sv.cutsTried++
	if sv.opt.noGraph {
		sv.work += int64(i) * int64(j-i) * int64(sv.n-j)
		return lcs3Len(sv.s[:i], sv.s[i:j], sv.s[j:])
	}
	sv.i, sv.j, sv.target = i, j, target
	if sv.opt.noPrune {
		sv.target = 0
	}
	clear(sv.memo)
	return int(sv.longest(0, i, j))
}

// search returns |X| for a longest cubic subsequence and a cut pair
// (i, j) that achieves it.
func (sv *solver) search() (best, bestI, bestJ int) {
	if sv.upper == 0 {
		return 0, 0, 0 // no letter occurs three times
	}
	cuts := sv.candidateCuts()
	// Look for an answer of length >= target. Start at the upper bound
	// and double the gap; the first stage that finds anything is optimal,
	// because every cut that could do better was examined in that stage.
	for gap := 0; ; gap = max(1, 2*gap) {
		sv.stages++
		target := max(1, sv.upper-gap)
		if sv.opt.noPrune {
			target = 1
		}
		first := target
		for _, c := range cuts {
			if c.bound < target {
				if sv.opt.noBound {
					continue
				}
				break // cuts are sorted, so no later cut can reach target
			}
			// Balance rule: build pairwise rows only while the bound work so
			// far is no more than the graph work so far. Where the graph is
			// cheap (rare letters, near-cubes) the bound would cost more
			// than it saves, and this keeps its overhead below the search.
			usePairwise := !sv.opt.noPairwise && sv.pwCells <= sv.work
			if usePairwise && sv.pairBound(c.i, c.j) < target {
				sv.pwSkips++
				continue // this cut cannot reach target
			}
			if r := sv.solveCut(c.i, c.j, target); r >= target {
				best, bestI, bestJ = r, c.i, c.j
				target = r + 1
			}
		}
		if best > 0 || first == 1 {
			return best, bestI, bestJ
		}
	}
}

// reconstruct returns a common subsequence of length k of the three
// pieces of cut (i, j) by walking the match graph along best edges.
// Unlike the baseline's traceback it needs no O(n^3) table.
func (sv *solver) reconstruct(i, j, k int) string {
	sv.i, sv.j, sv.target = i, j, k
	clear(sv.memo)
	x := make([]byte, 0, k)
	pa, pb, pc := 0, i, j
	for left := sv.longest(pa, pb, pc); left > 0; left-- {
		for l, ch := range sv.letters {
			na, nb, nc := int(sv.next[l][pa]), int(sv.next[l][pb]), int(sv.next[l][pc])
			if na < i && nb < j && nc < sv.n && sv.longest(na+1, nb+1, nc+1) == left-1 {
				x = append(x, ch)
				pa, pb, pc = na+1, nb+1, nc+1
				break
			}
		}
	}
	return string(x)
}

// solve returns a longest block X (so X·X·X is a longest cubic
// subsequence of s), the cut pair it was found at, and the solver with
// its counters.
func solve(s string, opt options) (x string, i, j int, sv *solver) {
	sv = newSolver(s, opt)
	best, i, j := sv.search()
	if best == 0 {
		return "", i, j, sv
	}
	return sv.reconstruct(i, j, best), i, j, sv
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
	csv := flag.Bool("csv", false, "print one CSV row: n,x_len,time_ms,work,heap_mb")
	var opt options
	flag.BoolVar(&opt.noCanonical, "no-canonical", false, "try every cut pair")
	flag.BoolVar(&opt.noBound, "no-bound", false, "do not order cuts by upper bound")
	flag.BoolVar(&opt.noGraph, "no-graph", false, "use the LCS3 table instead of the match graph")
	flag.BoolVar(&opt.noPrune, "no-prune", false, "no target pruning or doubling")
	flag.BoolVar(&opt.noPairwise, "no-pairwise", false, "do not use the pairwise-LCS bound")
	flag.Parse()
	s := readInput()

	start := time.Now()
	x, i, j, sv := solve(s, opt)
	elapsed := time.Since(start)

	if *csv {
		// HeapSys never shrinks, so it is a good proxy for peak heap use.
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		fmt.Printf("%d,%d,%.3f,%d,%.2f\n", len(s), len(x),
			float64(elapsed.Microseconds())/1000, sv.work,
			float64(m.HeapSys)/(1<<20))
		return
	}

	fmt.Printf("input:  %s (n=%d)\n", s, len(s))
	fmt.Printf("cuts:   i=%d, j=%d  ->  %q | %q | %q\n", i, j, s[:i], s[i:j], s[j:])
	fmt.Printf("X:      %q (|X| = %d)\n", x, len(x))
	fmt.Printf("cube:   %s (length %d)\n", strings.Join([]string{x, x, x}, "·"), 3*len(x))
	fmt.Printf("search: upper bound %d, %d stages, %d cuts solved, %d graph nodes\n",
		sv.upper, sv.stages, sv.cutsTried, sv.nodes)
	fmt.Printf("bounds: %d cuts skipped by the pairwise-LCS bound (%d LCS cells)\n",
		sv.pwSkips, sv.pwCells)
	fmt.Printf("time:   %v\n", elapsed)
}
