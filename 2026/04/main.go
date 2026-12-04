package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	_ "embed"
)

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "fatal: %v", err)
	os.Exit(1)
}

func print(format string, a ...any) {
	fmt.Fprintf(os.Stdout, format, a...)
	fmt.Fprintln(os.Stdout)
}

var (
	//go:embed input
	input string

	colors = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

	p2 = flag.Bool("p2", false, "part 2")
)

// rgbrgbrg		3	rgb
// ?rv			2	vr
// o??v???y		5	ovyvo
// ??bg?v??		4	bvbg
// ??b?????		1	b
// ???			1	r
// 				16

func main() {
	flag.Parse()
	if *p2 {
		input = strings.ReplaceAll(input, "\n", "")
	}

	var sum int
	for barcode := range strings.SplitSeq(input, "\n") {
		sum = sum + calc(barcode)
	}

	print("moves: %d", sum)
}

func calc(barcode string) int {
sequence:
	for seq := 1; seq <= len(barcode); seq++ {
		set := make([]rune, seq)
		for i := range seq {
			set[i] = '?'
		}

		for chunk := range slices.Chunk([]rune(barcode), seq) {
			for i, c := range chunk {
				if set[i] == '?' || set[i] == c || c == '?' {
					if set[i] == '?' {
						set[i] = c
					}
					continue
				}
				continue sequence
			}
		}
		return seq
	}
	return 0
}
