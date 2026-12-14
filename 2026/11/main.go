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
	day  = "11"
)

var (
	//go:embed input
	input string

	p2 = flag.Bool("p2", false, "part 2")
)

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		fatal(err)
	}
	return n
}

func solve() any {
	acc := atoi(year)

	if *p2 {
		lines := strings.Split(input, "\n")
		cond := func(f []string, a int) bool {
			if len(f) != 9 {
				return true
			}
			y := atoi(f[8])
			switch f[7] {
			case "<":
				return a < y
			case ">":
				return a > y
			}
			return false
		}

		undo := func(f []string, v int) int {
			if f[2] == "acc" {
				return v - atoi(f[4])
			}
			return atoi(f[2]) - v
		}

		// we work backwards form the operations until we reach the start again
		// THIS SHOULD SOLVE IT BUT AGAIN THE DAMN INPUT IS TO BIG
		cur := map[int]bool{2026: true}
		for i := len(lines) - 1; i >= 0; i-- {
			f := strings.Fields(lines[i])

			next := map[int]bool{}
			for v := range cur {
				if !cond(f, v) { // skipped: acc unchanged
					next[v] = true
				}
				if p := undo(f, v); cond(f, p) { // ran: invert the op
					next[p] = true
				}
			}

			cur = next
		}

		return len(cur)
	}

	for line := range strings.Lines(input) {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}

		if len(f) == 9 {
			y := atoi(f[8])
			if (f[7] == "<" && acc >= y) || (f[7] == ">" && acc <= y) {
				continue
			}
		}

		switch f[2] {
		case "acc":
			acc += atoi(f[4])
		default:
			acc = atoi(f[2]) - acc
		}
	}
	return acc
}

func main() {
	flag.Parse()
	print("%s - %s: %v", year, day, solve())
}
