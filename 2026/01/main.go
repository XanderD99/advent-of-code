package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
)

var (
	sep = []byte("\n")
)

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}

func main() {
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fatal(err)
	}

	count := make(map[int]int, 0)
	for bts := range bytes.SplitSeq(data, sep) {
		if nr, err := strconv.Atoi(string(bts)); err == nil {
			count[nr]++
		}
	}

	ls := make([][2]int, 0, len(count))
	for nr, c := range count {
		ls = append(ls, [2]int{nr, c})
	}

	sort.Slice(ls, func(i, j int) bool {
		a, b := ls[i], ls[j]

		if a[1] == b[1] {
			return a[0] > b[0]
		}

		return a[1] > b[1]
	})

	fmt.Printf("part 1: %d\n", product(ls[:3]))
	fmt.Printf("part 2: %d\n", product(ls[len(ls)-3:]))
}

func product(ls [][2]int) (product int) {
	product = 1
	for _, val := range ls {
		product = product * val[0]
	}
	return
}
