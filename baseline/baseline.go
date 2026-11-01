package main

import (
	"fmt"
	"os"
)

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
 
func main() {
	// Usage for now: go run ./baseline <a> <b> <c>
	// The full LCubS search over cut pairs is added in a later commit.
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: baseline <a> <b> <c>")
		os.Exit(1)
	}
	a, b, c := os.Args[1], os.Args[2], os.Args[3]
	fmt.Printf("LCS3(%q, %q, %q) = %d\n", a, b, c, lcs3Len(a, b, c))
}
