package main

import (
	"errors"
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
	day  = "07"
)

var (
	//go:embed input
	input string

	p2 = flag.Bool("p2", false, "part 2")

	instructions = make(map[string]string)

	notFound           = errors.New("not found")
	invalidInstruction = errors.New("invalid instruction")
)

func find(key string) (coord [2]int, err error) {
	instruction, ok := instructions[key]
	if !ok {
		return [2]int{}, notFound
	}

	var (
		x, y, dx, dy int
		a, b         string
	)
	if _, err := fmt.Sscanf(instruction, "%d,%d from %s", &dx, &dy, &a); err == nil {
		coord, err := find(a)

		return [2]int{coord[0] + dx, coord[1] + dy}, err
	}

	if _, err := fmt.Sscanf(instruction, "between %s and %s", &a, &b); err == nil {
		coordA, errA := find(a)
		coordB, errB := find(b)

		return [2]int{(coordA[0] + coordB[0]) / 2, (coordA[1] + coordB[1]) / 2}, errors.Join(errA, errB)
	}

	if _, err := fmt.Sscanf(instruction, "at %d,%d", &x, &y); err == nil {
		return [2]int{x, y}, nil
	}

	print("invalid instruction %s for %s", instruction, key)
	return [2]int{}, invalidInstruction
}

func solve() any {
	for line := range strings.SplitSeq(input, "\n") {
		split := strings.Split(line, "is")
		key := strings.TrimSpace(split[0])
		instruction := strings.TrimSpace(split[1])
		instructions[key] = instruction
	}

	if coord, err := find(os.Args[1]); err == nil {
		return coord
	}
	fatal(fmt.Errorf("failed to find %s", os.Args[1]))
	return ""
}

func main() {
	flag.Parse()

	// input = `A is at 10606,13707
	// B is +17,-161 from A
	// C is -91,+60 from D
	// E is at 10379,13888
	// G is +0,-0 from H
	// SHOVEL is between F and C
	// F is at 9960,13817
	// D is between E and B`

	print("%s - %s: %v", year, day, solve())
}
