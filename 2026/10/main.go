package main

import (
	"flag"
	"fmt"
	"os"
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
	day  = "10"

	path    rune = '.'
	crystal rune = '#'
	robot   rune = '@'
	shelter rune = 'S'
)

var ( // lets place flags here
	p2 = flag.Bool("p2", false, "part 2")
)

var (
	//go:embed input
	input string

	labyrinths = strings.Split(input, "\n\n")
)

type move int

const (
	up move = iota
	down
	left
	right
)

func (m move) String() string {
	return []string{"U", "D", "L", "R"}[m]
}

type queue[T any] struct{ i []T }

func (q *queue[T]) len() int { return len(q.i) }
func (q *queue[T]) enq(v T)  { q.i = append(q.i, v) }
func (q *queue[T]) deq() T {
	var zero T
	if len(q.i) == 0 {
		return zero
	}
	item := q.i[0]
	q.i = q.i[1:]
	return item
}

func solve() any {
	product := 1

	for i := range labyrinths {
		w, labyrinth := len(strings.Split(labyrinths[i], "\n")[0]), []rune(strings.ReplaceAll(labyrinths[i], "\n", ""))

		isMove := func(at int) bool {
			return labyrinth[at] == path || labyrinth[at] == shelter
		}

		doMove := func(move move, from int) int {
			switch move {
			case up:
				return from - w
			case down:
				return from + w
			case left:
				return from - 1
			case right:
				return from + 1
			}
			return -1
		}

		movesAt := func(at int) []move {
			moves := make([]move, 0)

			// top, bottom, left, right := at-w, at+w, at-1, at+1
			if t := at - w; t > 0 && isMove(t) {
				moves = append(moves, up)
			}
			if b := at + w; b < len(labyrinth) && isMove(b) {
				moves = append(moves, down)
			}
			if l := at - 1; l%w > 0 && isMove(l) {
				moves = append(moves, left)
			}
			if r := at + 1; r%w < w-1 && isMove(r) {
				moves = append(moves, right)
			}

			return moves
		}

		robots, shelters := make([]int, 0), make([]int, 0)
		for i := range labyrinth {
			switch labyrinth[i] {
			case robot:
				robots = append(robots, i)
			case shelter:
				shelters = append(shelters, i)
			}
		}

		print("robots: %d", len(robots))
		var sum int
		for i := range robots {
			robot, shelter := robots[i], shelters[i]

			q := queue[int]{}
			p := make(map[int]struct {
				parent int
				m      move
			})
			seen := make(map[int]bool)
			q.enq(robot)
		procedure:
			for q.len() > 0 {
				at := q.deq()
				// print("at: %s (%d,%d)", string(labyrinth[at]), at%w, at/w)
				if at == shelter {
					break procedure
				}

				for _, m := range movesAt(at) {
					if next := doMove(m, at); !seen[next] {
						seen[next] = true
						p[next] = struct {
							parent int
							m      move
						}{parent: at, m: m}
						q.enq(next)
					}
				}
			}

			// reverse follow the p map until we find robot
			at := shelter
			var str string
			for at != robot {
				at, str = p[at].parent, p[at].m.String()+str
			}

			sum = sum + len(str)
		}

		product = product * sum
	}

	return product
}

func main() {
	flag.Parse()
	print("%s - %s: %v", year, day, solve())
}
