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

func run(program string, acc int) int {
	for line := range strings.Lines(program) {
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

func solve() any {
	start := atoi(flag.Arg(0))

	return run(input, start)
}

func main() {
	flag.Parse()
	print("%s - %s: %v", year, day, solve())
}
