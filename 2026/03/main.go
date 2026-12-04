package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	_ "embed"
)

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "fatal: %v", err)
	os.Exit(1)
}

func print(a ...any) {
	fmt.Fprintln(os.Stdout, a...)
}

var (
	//go:embed input
	input string
	tree  byte = '#'
	p2         = flag.Bool("p2", false, "part 2")
)

func main() {
	flag.Parse()
	print("squares: ", solve(input))
}

func isTree(t byte) bool {
	return t == tree
}

// we find 4 points, a (x1, y1), b (x2, y2), c (x3, y3), and d (x4, y4).
//  b
//#...#
//.....
//..... h
//.....
//#...#
// A (x1, y1)
// B (x2: x1 + b, y2: y1 + h)
// C (x3: x2 - h, y3: y2 + b)
// D (x4: x1 - h, y3: y1 + b)

func solve(input string) (squares int) {
	lines := strings.Split(input, "\n")

	for y1 := range lines {
		for x1 := range lines[y1] {
			lpad, rpad := x1, len(lines[0])-x1

			for h := 0; h <= lpad; h++ {
				if (h > 0 && !*p2) || y1+h >= len(lines) {
					break
				}

				for b := 1; b < min(rpad, len(lines)-(y1+h)); b++ {
					x2, y2 := x1+b, y1+h
					x3, y3 := x2-h, y2+b
					x4, y4 := x1-h, y1+b

					if isTree(lines[y1][x1]) && isTree(lines[y2][x2]) && isTree(lines[y3][x3]) && isTree(lines[y4][x4]) {
						squares++
					}
				}
			}
		}
	}
	return
}
