package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	_ "embed"
)

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "fatal: %v\n", err)
	os.Exit(1)
}

func print(format string, a ...any) {
	fmt.Fprintf(os.Stdout, format, a...)
	fmt.Fprintln(os.Stdout)
}

const (
	year = "2026"
	day  = "06"
)

var (
	//go:embed input
	input string

	p2 = flag.Int("p2", 0, "part 2")

	want = [3][2]int{{47, 30}, {29, 59}, {56, 35}}
)

func solve(input string) any {
	m := make(map[int][]int)

	for line := range strings.SplitSeq(input, "\n") {
		split := strings.Split(line, "-")
		key := split[0]

		for link := range strings.SplitSeq(split[1], ",") {
			a, _ := strconv.Atoi(key)
			b, _ := strconv.Atoi(link)
			m[a], m[b] = append(m[a], b), append(m[b], a)
		}
	}

	grid := build(m)
	if *p2 == 0 {
		return grid[len(grid)/2][len(grid[0])/2]
	}

	// Reverse lookup: light ID -> (row, col) in our grid.
	pos := map[int][2]int{}
	for r, row := range grid {
		for c, id := range row {
			pos[id] = [2]int{r, c}
		}
	}

	// place tries all 8 orientations of the grid (swap or not × flip each axis),
	for _, swap := range []bool{false, true} {
		for _, sx := range []int{1, -1} {
			for _, sy := range []int{1, -1} {
				turn := func(p [2]int) [2]int {
					if swap {
						p[0], p[1] = p[1], p[0]
					}
					return [2]int{p[0] * sx, p[1] * sy}
				}

				// Slide that moves light 1 onto its target; every light shares it.
				p1 := turn(pos[1])
				dx, dy := want[0][0]-p1[0], want[0][1]-p1[1]

				// Lights 2 and 3 must land on want[1] and want[2] too.
				pos2, pos3 := turn(pos[2]), turn(pos[3])
				if (pos2[0]+dx == want[1][0] && pos2[1]+dy == want[1][1]) && pos3[0]+dx == want[2][0] && pos3[1]+dy == want[2][1] {
					p := turn(pos[*p2])
					return [2]int{p[0] + dx, p[1] + dy}

				}
			}
		}
	}
	panic("no orientation fits")
}

// build lays the lights out as a square grid, starting from any corner.
// Degree tells position: 2 = corner, 3 = edge, 4 = interior.
func build(m map[int][]int) [][]int {
	var corner int
	for k, n := range m {
		if len(n) == 2 {
			corner = k
			break
		}
	}

	// First row: walk the edge from the corner to the next corner,
	// skipping degree-4 neighbours since those lead inward.
	seen := map[int]bool{corner: true}
	row := []int{corner}
	prev, cur := -1, corner
	for {
		next := -1
		for _, n := range m[cur] {
			if n != prev && !seen[n] && len(m[n]) < 4 {
				next = n
				break
			}
		}
		if next == -1 {
			break
		}
		seen[next] = true
		row = append(row, next)
		prev, cur = cur, next
		if len(m[cur]) == 2 {
			break
		}
	}

	// Each next int: the only unseen neighbour of a light is the one below it.
	grid := [][]int{row}
	for len(grid) < len(row) {
		above := grid[len(grid)-1]
		next := make([]int, len(above))
		for c, id := range above {
			for _, n := range m[id] {
				if !seen[n] {
					next[c] = n
					break
				}
			}
			seen[next[c]] = true
		}
		grid = append(grid, next)
	}
	return grid
}

func main() {
	flag.Parse()

	print("%s - %s: %v", year, day, solve(input))
}
