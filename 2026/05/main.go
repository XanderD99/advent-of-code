package main

import (
	"flag"
	"fmt"
	"math"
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
	day  = "05"
)

var (
	//go:embed input
	input string

	p2 = flag.Bool("p2", false, "part 2")

	actions = strings.Split(input, " ")
	seen    = make(map[int]bool)
	sum     = 0
)

func sequence(value, depth int) {
	if !*p2 && depth == 3 {
		return
	}

	for _, action := range actions {
		after := doAction(value, action)
		if *p2 && after > 9999 {
			continue
		}

		isNew := !seen[after]
		if isNew {
			seen[after] = true
			sum += after
		}

		if !*p2 || isNew { // part 2: only explore rooms we haven't been in
			sequence(after, depth+1)
		}
	}
}

func doAction(value int, action string) int {
	var a, b int
	if _, err := fmt.Sscanf(action, "[bksp]"); err == nil {
		return int(math.Floor(float64(value) / 10))
	}

	if _, err := fmt.Sscanf(action, "[oct]"); err == nil {
		i, _ := strconv.Atoi(fmt.Sprintf("%o", value))
		return int(i)
	}

	if _, err := fmt.Sscanf(action, "[%d]", &a); err == nil {
		return (value * 10) + a
	}

	if _, err := fmt.Sscanf(action, "[/%d]", &a); err == nil {
		return value / a
	}

	if _, err := fmt.Sscanf(action, "[*%d]", &a); err == nil {
		return value * a
	}

	if _, err := fmt.Sscanf(action, "[%d->%d]", &a, &b); err == nil {
		s := strings.ReplaceAll(fmt.Sprint(value), fmt.Sprint(a), fmt.Sprint(b))
		n, _ := strconv.Atoi(s)
		return n
	}

	return 0
}

func main() {
	flag.Parse()

	sequence(0, 0)
	print("%s - %s: %v", year, day, sum)
}
