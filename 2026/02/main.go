package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"sort"
)

var (
	roygbv = []byte("roygbv")
	ln     = len(roygbv)

	s = flag.Bool("sort", false, "sort to get longest possible distance.")
)

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func print(a ...any) {
	fmt.Fprintln(os.Stdout, a...)
}

func indexOf(b byte) int {
	idx := slices.Index(roygbv, b)
	if idx == -1 {
		fatal(fmt.Errorf("byte %s not found in %s", string(b), string(roygbv)))
	}
	return idx
}

func read() []byte {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fatal(err)
	}

	return bytes.TrimSpace(data)
}

func main() {
	flag.Parse()

	data := read()

	if *s {
		sort.Slice(data, func(i, j int) bool { return distTo(roygbv[0], data[i]) >= distTo(roygbv[0], data[j]) })
	}

	print("traveled: ", solve(data))
}

func distTo(from, to byte) int {
	idxFrom, idxTo := indexOf(from), indexOf(to)
	switch {
	case idxFrom > idxTo: // (eg. from: 4, to: 2 => dist: 3) 5, 4 => 5
		return (ln - idxFrom) + idxTo
	case idxFrom < idxTo: // (eg. from: 0, to: 4 => dist: 4)
		return idxTo - idxFrom
	default:
		return ln
	}
}

func solve(data []byte) (traveled int) {
	curr := roygbv[0]
	for _, next := range data {
		curr, traveled = next, traveled+distTo(curr, next)
	}
	return
}
