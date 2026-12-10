package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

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
	day  = "09"
)

var (
	//go:embed input
	input string
	// 	input = `..........
	// .|.F..|...
	// ..|....-..
	// ...L.F-..J
	// L...#...-.
	// .....-...|
	// ..7#L..|..
	// |.........
	// ..||..-.-.
	// ..........`

	lines       = strings.Split(input, "\n")
	w, h, stack = len(lines[0]), len(lines), []rune(strings.Join(lines, ""))

	p2  = flag.String("p2", "", "part 2 algorithm: dfs")
	viz = flag.Duration("viz", 0, "redraw the grid every step, pausing this long per frame")

	// tiles
	obstruction = '#'
	damage      = '.'
	vertical    = '|'
	horizontal  = '-'
	topLeft     = 'F'
	topRight    = '7'
	bottomLeft  = 'L'
	bottomRight = 'J'

	times = map[rune]int{
		vertical:    2,
		horizontal:  3,
		topLeft:     5,
		topRight:    7,
		bottomLeft:  11,
		bottomRight: 13,
	}
)

func validAt(value, top, left, right, bottom rune) bool {
	matchAny := func(r rune, opts ...rune) bool {
		opts = append(opts, damage)
		return slices.Contains(opts, r)
	}

	var t, b, l, r bool

	switch value {
	case vertical: // |
		t = matchAny(top, vertical, topLeft, topRight)
		b = matchAny(bottom, vertical, bottomLeft, bottomRight)
		l = matchAny(left, 0, obstruction, vertical, bottomRight, topRight)
		r = matchAny(right, 0, obstruction, vertical, bottomLeft, topLeft)
	case horizontal: // -
		t = matchAny(top, 0, obstruction, horizontal, bottomLeft, bottomRight)
		b = matchAny(bottom, 0, obstruction, horizontal, topLeft, topRight)
		l = matchAny(left, horizontal, bottomLeft, topLeft)
		r = matchAny(right, horizontal, bottomRight, topRight)
	case topLeft: // F
		t = matchAny(top, 0, obstruction, horizontal, bottomLeft, bottomRight)
		b = matchAny(bottom, bottomLeft, bottomRight, vertical)
		l = matchAny(left, 0, obstruction, vertical, topRight, bottomRight)
		r = matchAny(right, horizontal, topRight, bottomRight)
	case topRight: // 7
		t = matchAny(top, 0, obstruction, horizontal, bottomLeft, bottomRight)
		b = matchAny(bottom, bottomLeft, bottomRight, vertical)
		l = matchAny(left, bottomLeft, topLeft, horizontal)
		r = matchAny(right, 0, obstruction, vertical, bottomLeft, topLeft)
	case bottomLeft: // L
		t = matchAny(top, vertical, topRight, topLeft)
		b = matchAny(bottom, 0, obstruction, horizontal, topLeft, topRight)
		l = matchAny(left, 0, obstruction, vertical, bottomRight, topRight)
		r = matchAny(right, horizontal, bottomRight, topRight)
	case bottomRight: // J
		t = matchAny(top, vertical, topRight, topLeft)
		b = matchAny(bottom, 0, obstruction, horizontal, topLeft, topRight)
		l = matchAny(left, horizontal, topLeft, bottomLeft)
		r = matchAny(right, 0, obstruction, vertical, bottomLeft, topLeft)
	}

	return t && b && l && r
}

func validTilesAt(i int) []rune {
	var top, left, right, bottom rune
	if i-w >= 0 {
		top = stack[i-w]
	}

	if i+w < len(stack) {
		bottom = stack[i+w]
	}

	if i%w > 0 {
		left = stack[i-1]
	}

	if i%w < w-1 {
		right = stack[i+1]
	}

	return slices.DeleteFunc([]rune{vertical, horizontal, topLeft, topRight, bottomLeft, bottomRight}, func(r rune) bool { return !validAt(r, top, left, right, bottom) })
}

func move(i int, t rune) [2]int {
	top, bottom, left, right := i-w, i+w, -1, -1
	if top < 0 {
		top = -1
	}
	if bottom >= len(stack) {
		bottom = -1
	}
	if i%w > 0 {
		left = i - 1
	}
	if i%w < w-1 {
		right = i + 1
	}

	switch t {
	case vertical:
		return [2]int{top, bottom}
	case horizontal:
		return [2]int{left, right}
	case topLeft:
		return [2]int{bottom, right}
	case topRight:
		return [2]int{bottom, left}
	case bottomLeft:
		return [2]int{top, right}
	case bottomRight:
		return [2]int{top, left}
	}
	return [2]int{-1, -1}
}

// rainbow walks the xterm-256 color cube red → yellow → green → cyan → blue → magenta.
var rainbow = []int{196, 202, 208, 214, 220, 226, 190, 154, 118, 82, 46, 47, 48, 49, 50, 51, 45, 39, 33, 27, 21, 57, 93, 129, 165, 201, 200, 199, 198, 197}

var glyphs = map[rune]rune{
	vertical:    '│',
	horizontal:  '─',
	topLeft:     '┌',
	topRight:    '┐',
	bottomLeft:  '└',
	bottomRight: '┘',
	obstruction: '█',
}

// draw repaints the grid in place. order[i] > 0 marks a cell as the order[i]-th
// placed; span placements sweep the rainbow once, span 0 draws them plain.
// head is the cell being worked on.
func draw(order []int, span, head int, dying map[int]bool) {
	var b strings.Builder
	b.WriteString("\033[H\033[J")
	for i, r := range stack {
		switch {
		case dying[i]:
			b.WriteString("\033[1;39m")
		case i == head:
			b.WriteString("\033[1;5;39m")
		case order[i] > 0 && span == 0:
			b.WriteString("\033[1;38;5;32m")
		case order[i] > 0:
			fmt.Fprintf(&b, "\033[1;38;5;%dm", rainbow[(order[i]-1)*len(rainbow)/span%len(rainbow)])
		case r == obstruction:
			b.WriteString("\033[1;38;5;196;48;5;52m")
		case r == damage:
			b.WriteString("\033[2;38;5;240m")
		default:
			b.WriteString("\033[38;5;244m")
		}
		if g, ok := glyphs[r]; ok {
			r = g
		}
		b.WriteRune(r)
		b.WriteString("\033[0m")
		if i%w == w-1 {
			b.WriteByte('\n')
		}
	}
	os.Stdout.WriteString(b.String())
	time.Sleep(*viz)
}

func solve() any {
	// lines := strings.Split(input, "\n")
	// w, h, stack := len(lines[0]), len(lines), []rune(strings.Join(lines, ""))

	filled := make([]int, len(stack))
	for i := 0; i < w*h; {
		// x, y := i%w, i/w
		if stack[i] == damage {
			if tiles := validTilesAt(i); len(tiles) == 1 {
				stack[i], filled[i] = tiles[0], 1
				if *viz > 0 {
					draw(filled, 0, i, nil)
				}
				i = max(0, i-w)
				continue
			}
		}

		i++
	}

	if *p2 == "dfs" {
		orig := slices.Clone(stack)

		start, total := -1, 0
		for i, r := range stack {
			if r == obstruction {
				continue
			}
			total++
			if start < 0 {
				start = i
			}
		}

		optionsAt := func(i int) []rune {
			if orig[i] != damage {
				return []rune{orig[i]}
			}
			return validTilesAt(i)
		}

		type note struct {
			i       int    // where I am
			from    int    // the cell I came from
			options []rune // shapes I haven't tried here yet
		}

		onPath := make([]bool, len(stack))
		onPath[start] = true
		trail := []note{{i: start, from: -1, options: optionsAt(start)}}

		trailOrder := func() []int {
			order := make([]int, len(stack))
			for k, n := range trail {
				order[n.i] = k + 1
			}
			return order
		}

		for len(trail) > 0 {
			top := &trail[len(trail)-1]
			if *viz > 0 {
				draw(trailOrder(), len(trail), top.i, nil)
			}

			if len(top.options) == 0 {
				if *viz > 0 {
					dying := map[int]bool{}
					for k := len(trail) - 1; k >= 0 && len(trail[k].options) == 0; k-- {
						dying[trail[k].i] = true
					}
					order := trailOrder()
					for range 5 {
						draw(order, len(trail), -1, dying)
					}
				}

				// we go back to split not just back to the previous one, skipping some loops
				for len(trail) > 0 && len(trail[len(trail)-1].options) == 0 {
					n := trail[len(trail)-1]
					stack[n.i], onPath[n.i], trail = orig[n.i], false, trail[:len(trail)-1]
				}

				// go back a step
				// stack[top.i], onPath[top.i], trail = orig[top.i], false, trail[:len(trail)-1]
				continue
			}

			opt := top.options[0]
			top.options = top.options[1:]

			ends := move(top.i, opt)
			from := top.from
			if top.i == start {
				from = ends[0] // leave the start through ends[1], come back through ends[0]
			}

			var next int
			switch from {
			case ends[0]:
				next = ends[1]
			case ends[1]:
				next = ends[0]
			default:
				continue // shape doesn't connect back to where I came from
			}
			if from < 0 || next < 0 {
				continue
			}

			stack[top.i] = opt

			if next == start {
				if len(trail) == total && move(start, stack[start])[0] == top.i {
					break
				}
				continue
			}

			if onPath[next] || stack[next] == obstruction {
				continue
			}

			onPath[next] = true
			trail = append(trail, note{i: next, from: top.i, options: optionsAt(next)})
		}

		if *viz > 0 {
			draw(trailOrder(), len(trail), -1, nil)
		}

		if len(trail) == 0 {
			fatal(fmt.Errorf("no closed loop covers every trace"))
		}
	}

	var sum int
	for i := 0; i < w*h; i++ {
		x, y := i%w, i/w
		sum = sum + (times[stack[i]] * (1 + y + (1000 * x)))
	}

	return sum
}

func main() {
	flag.Parse()
	switch *p2 {
	case "", "dfs":
	default:
		fatal(fmt.Errorf("unknown -p2 algorithm %q, want dfs", *p2))
	}

	print("%s - %s: %v", year, day, solve())
}
