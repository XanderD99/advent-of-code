package main

import (
	"flag"
	"fmt"
	"os"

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
	day  = "08"
)

var (
	//go:embed input
	input string

	p2 = flag.Bool("p2", false, "part 2")

	format = "Seed: %s\nPassword start: %d\nPassword length: %d"
)

func solve() any {
	var (
		seed          string
		start, length int
	)

	fmt.Sscanf(input, format, &seed, &start, &length)

	if *p2 {
		start = start + 100000000000000
	}

	// every letter is reused so from the big number we can count back
	// and back again until we reach a number that is part of the seed
	// we do this for each length of the desired password
	letters := make([]byte, length)
	for i := range letters {
		position := start - 1 + i // puzzle is 1-indexed
		// trace the letter back to where it was copied from, until it lands in the seed
		for position >= len(seed) {
			// step N appends N letters, so after N steps the string is seed + N(N+1)/2 long
			step := 1 // count steps until one of them reaches past position.
			for len(seed)+step*(step+1)/2 <= position {
				step++
			}

			// how far into this step's appended block we are
			offset := position - (len(seed) + (step-1)*(step)/2)
			// step N copies positions N-1..2N-2 reversed, so the block starts with the last one
			lastSourcePosition := 2*step - 2

			position = lastSourcePosition - offset
		}
		letters[i] = seed[position]
	}
	return string(letters)

}

func main() {
	flag.Parse()
	// input = "Seed: abcde\nPassword start: 60\nPassword length: 8"

	print("%s - %s: %v", year, day, solve())
}
