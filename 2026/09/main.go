package main

import (
	"flag"
	"fmt"
	"math/bits"
	"os"
	"os/signal"
	"slices"
	"strings"
	"sync"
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

	// tiles
	obstruction = '#'
	damage      = '.'
	vertical    = '|'
	horizontal  = '-'
	topLeft     = 'F'
	topRight    = '7'
	bottomLeft  = 'L'
	bottomRight = 'J'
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

	p2    = flag.String("p2", "", "part 2 algorithm: dfs or sudoku")
	fps   = flag.Int("fps", 0, "show the solver at this many frames per second, in real time (0: off)")
	steps = flag.Bool("steps", false, "with -fps: draw every change as its own frame instead of skipping to real time")
	viz   time.Duration // time per frame, from -fps; 0 means no drawing

	shapes = []rune{vertical, horizontal, topLeft, topRight, bottomLeft, bottomRight}

	times = map[rune]int{
		vertical:    2,
		horizontal:  3,
		topLeft:     5,
		topRight:    7,
		bottomLeft:  11,
		bottomRight: 13,
	}

	// rainbow walks the xterm-256 color cube red → yellow → green → cyan → blue → magenta.
	rainbow = []int{196, 202, 208, 214, 220, 226, 190, 154, 118, 82, 46, 47, 48, 49, 50, 51, 45, 39, 33, 27, 21, 57, 93, 129, 165, 201, 200, 199, 198, 197}

	glyphs = map[rune]rune{
		vertical:    '│',
		horizontal:  '─',
		topLeft:     '╭',
		topRight:    '╮',
		bottomLeft:  '╰',
		bottomRight: '╯',
		obstruction: '◼',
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

	return slices.DeleteFunc(slices.Clone(shapes), func(r rune) bool { return !validAt(r, top, left, right, bottom) })
}

func neighbors(i int) [4]int {
	v, h := move(i, vertical), move(i, horizontal)
	return [4]int{v[0], v[1], h[0], h[1]}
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

// screen keeps a frame and the Ctrl+C clear from writing over each other.
var screen sync.Mutex

// clearScreen wipes the animation and resets the colors, leaving an empty terminal.
func clearScreen() {
	os.Stdout.WriteString("\033[?2026l\033[0m\033[H\033[2J")
}

// nextFrame is when the next frame is due; viz is the time between frames.
var nextFrame time.Time

// frameDue reports whether a step should be drawn: with -steps every one is, otherwise
// the solver runs at full speed and only shows its state when the next frame is due.
func frameDue() bool {
	return viz > 0 && (*steps || !time.Now().Before(nextFrame))
}

// draw repaints the grid in place. order[i] > 0 marks a cell as the order[i]-th
// placed; span placements sweep the rainbow once, span 0 draws them plain.
// head is the cell being worked on.
func draw(order []int, span, head int, dying map[int]bool) {
	time.Sleep(time.Until(nextFrame))
	var b strings.Builder
	// overwrite in place rather than erase first, and let terminals that support
	// synchronized output (mode 2026) show the frame all at once
	b.WriteString("\033[?2026h\033[H")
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
			b.WriteString("\033[38;5;88m")
		case r == damage:
			b.WriteString("\033[2;38;5;240m")
		default:
			b.WriteString("\033[38;5;244m")
		}
		// two columns per cell, since a terminal cell is about twice as tall as it is wide
		pad := ' '
		if r == horizontal || r == topLeft || r == bottomLeft {
			pad = glyphs[horizontal]
		}
		if g, ok := glyphs[r]; ok {
			r = g
		}
		b.WriteRune(r)
		b.WriteRune(pad)
		b.WriteString("\033[0m")
		if i%w == w-1 {
			b.WriteString("\033[K\n")
		}
	}
	b.WriteString("\033[J\033[?2026l")
	screen.Lock()
	os.Stdout.WriteString(b.String())
	screen.Unlock()
	nextFrame = time.Now().Add(viz)
}

// fill places every damaged tile that only one shape fits, which is all part 1 needs.
func fill() {
	filled := make([]int, len(stack))
	for i := 0; i < w*h; {
		// x, y := i%w, i/w
		if stack[i] == damage {
			if tiles := validTilesAt(i); len(tiles) == 1 {
				stack[i], filled[i] = tiles[0], 1
				if frameDue() {
					draw(filled, 0, i, nil)
				}
				i = max(0, i-w)
				continue
			}
		}

		i++
	}
}

// dfs grows one path from the first open cell and backtracks when it dead-ends.
// https://en.wikipedia.org/wiki/Depth-first_search
func dfs() {
	fill()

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
		if frameDue() {
			draw(trailOrder(), len(trail), top.i, nil)
		}

		if len(top.options) == 0 {
			if viz > 0 {
				dying := map[int]bool{}
				for k := len(trail) - 1; k >= 0 && len(trail[k].options) == 0; k-- {
					dying[trail[k].i] = true
				}
				order := trailOrder()
				for f := range 5 {
					if f%2 == 0 {
						draw(order, len(trail), -1, dying)
					} else {
						draw(order, len(trail), -1, nil)
					}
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

	if viz > 0 {
		draw(trailOrder(), len(trail), -1, nil)
	}

	if len(trail) == 0 {
		fatal(fmt.Errorf("no closed loop covers every trace"))
	}
}

// sudoku fills the board like a Sudoku with pencil marks: every cell keeps the
// tiles that could still go there, crosses off the ones no neighbor agrees with or
// that would close a small loop, and guesses at the shortest list when stuck.
// https://en.wikipedia.org/wiki/Constraint_satisfaction_problem
func sudoku() {
	only := func(c uint8) rune { return shapes[bits.TrailingZeros8(c)] } // the tile of a solved cell
	solid := func(c uint8) bool { return bits.OnesCount8(c) == 1 }

	orig := slices.Clone(stack)
	cand := make([]uint8, len(stack)) // bit k set: shapes[k] could still go in this cell
	start, total := -1, 0
	for i, r := range stack {
		switch r {
		case obstruction:
			continue
		case damage:
			cand[i] = 1<<len(shapes) - 1
		default:
			cand[i] = 1 << slices.Index(shapes, r)
		}
		total++
		if start < 0 {
			start = i
		}
	}

	points := func(i int, t rune, n int) bool {
		e := move(i, t)
		return e[0] == n || e[1] == n
	}

	// end follows the solved cells from i, which I entered from `from`, and
	// returns the last cell of that piece of path and how many cells it has
	end := func(i, from int) (int, int) {
		n := 1
		for ; n <= total; n++ {
			next := move(i, only(cand[i]))[0]
			if next == from {
				next = move(i, only(cand[i]))[1]
			}
			if next < 0 || !solid(cand[next]) || !points(next, only(cand[next]), i) {
				break
			}
			from, i = i, next
		}
		return i, n
	}

	fits := func(i int, t rune) bool {
		ends := move(i, t)
		for _, n := range neighbors(i) {
			want := n == ends[0] || n == ends[1]
			if n < 0 || cand[n] == 0 {
				if want {
					return false // I'd point off the board or into #
				}
				continue
			}
			agrees := false
			for k, u := range shapes {
				if cand[n]&(1<<k) != 0 && points(n, u, i) == want {
					agrees = true
					break
				}
			}
			if !agrees {
				return false // no tile left over there agrees with me
			}
		}

		// both my ends are solved and belong to the same piece: I'd close a loop
		// that doesn't go through every cell yet
		a, b := ends[0], ends[1]
		if solid(cand[a]) && solid(cand[b]) {
			if last, n := end(a, i); last == b && n+1 < total {
				return false
			}
		}
		return true
	}

	var queue []int // cells to check again
	recheck := func(i int) {
		for _, n := range neighbors(i) {
			if n >= 0 && cand[n] != 0 {
				queue = append(queue, n)
			}
		}
	}
	solved := func(i int) {
		recheck(i)
		// the piece I joined got longer, so the cells next to its far ends may now close a loop
		for _, n := range move(i, only(cand[i])) {
			if n >= 0 && solid(cand[n]) && points(n, only(cand[n]), i) {
				last, _ := end(n, i)
				recheck(last)
			}
		}

		if frameDue() {
			order := make([]int, len(stack))
			for k := range order {
				if orig[k] == damage && solid(cand[k]) {
					order[k], stack[k] = 1, only(cand[k])
				}
			}
			draw(order, 0, i, nil)
		}
	}

	cross := func() bool {
		for len(queue) > 0 {
			i := queue[len(queue)-1]
			queue = queue[:len(queue)-1]

			keep := cand[i]
			for k, t := range shapes {
				if keep&(1<<k) != 0 && !fits(i, t) {
					keep &^= 1 << k
				}
			}
			switch keep {
			case 0:
				return false
			case cand[i]:
				continue
			}
			cand[i] = keep
			if solid(keep) {
				solved(i)
			} else {
				recheck(i)
			}
		}
		return true
	}

	pick := func() int {
		best := -1
		for i, c := range cand {
			if bits.OnesCount8(c) > 1 && (best < 0 || bits.OnesCount8(c) < bits.OnesCount8(cand[best])) {
				best = i
			}
		}
		return best
	}

	oneLoop := func() bool {
		prev, cur := -1, start
		for n := 1; n <= total; n++ {
			next := move(cur, only(cand[cur]))
			if next[0] == prev {
				prev, cur = cur, next[1]
			} else {
				prev, cur = cur, next[0]
			}
			if cur == start {
				return n == total
			}
		}
		return false
	}

	type guess struct {
		before []uint8 // the pencil marks before I guessed
		i      int     // the cell I'm guessing
		rest   uint8   // tiles I haven't tried there yet
	}
	var guesses []guess

	for i, c := range cand {
		if c != 0 {
			queue = append(queue, i)
		}
	}
	for ok := cross(); ; {
		if ok {
			i := pick()
			if i < 0 && oneLoop() {
				break
			}
			if i >= 0 {
				guesses = append(guesses, guess{slices.Clone(cand), i, cand[i]})
			}
		}

		if len(guesses) == 0 {
			fatal(fmt.Errorf("no closed loop covers every trace"))
		}
		g := &guesses[len(guesses)-1]
		if g.rest == 0 {
			guesses, ok = guesses[:len(guesses)-1], false
			continue
		}
		try := uint8(1) << bits.TrailingZeros8(g.rest)
		cand, queue = slices.Clone(g.before), nil
		cand[g.i], g.rest = try, g.rest&^try
		solved(g.i)
		ok = cross()
	}

	for i, c := range cand {
		if solid(c) {
			stack[i] = only(c)
		}
	}

	if viz > 0 {
		// paint the loop from start round to the finish, about 200 frames whatever its length
		order, prev, cur, step := make([]int, len(stack)), -1, start, max(1, total/200)
		for k := 1; order[cur] == 0; k++ {
			order[cur] = k
			if k%step == 0 {
				draw(order, total, cur, nil)
			}
			if next := move(cur, stack[cur]); next[0] == prev {
				prev, cur = cur, next[1]
			} else {
				prev, cur = cur, next[0]
			}
		}
		draw(order, total, -1, nil)
	}
}

func solve() (sum int) {
	switch *p2 {
	case "dfs": // this was fun, but it would take forever
		dfs()
	case "sudoku": // thank you YSAP
		sudoku()
	default:
		fill()
	}

	for i := 0; i < w*h; i++ {
		x, y := i%w, i/w
		sum = sum + (times[stack[i]] * (1 + y + (1000 * x)))
	}
	return
}

func main() {
	flag.Parse()
	if *fps > 0 {
		viz = time.Second / time.Duration(*fps)
	}
	if viz > 0 {
		go func() {
			sig := make(chan os.Signal, 1)
			signal.Notify(sig, os.Interrupt)
			<-sig
			screen.Lock() // held until exit, so no frame lands after the clear
			clearScreen()
			os.Exit(130)
		}()
	}
	switch *p2 {
	case "", "dfs", "sudoku":
	default:
		fatal(fmt.Errorf("unknown -p2 algorithm %q, want dfs or sudoku", *p2))
	}

	print("%s - %s: %v", year, day, solve())
}
