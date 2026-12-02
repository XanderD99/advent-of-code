package main

import (
	"slices"
	"testing"
)

type test struct {
	input  []byte
	expect int
}

func TestMain(t *testing.T) {
	tests := []test{
		{input: []byte("obbvb"), expect: 16},
		{input: []byte("roygbv"), expect: 11},
		{input: []byte("vbgyor"), expect: 30},
		{input: []byte("vvvvvv"), expect: 35},
	}

	for test := range slices.Values(tests) {
		res := solve(test.input)
		if test.expect != res {
			t.Errorf("%s failed, expect: %d, got: %d", test.input, test.expect, res)
		}
	}
}
