package main

import (
	"strconv"
	"testing"
)

func TestFib(t *testing.T) {
	for _, tc := range []struct{ n, want int }{
		{0, 0}, {1, 1}, {2, 1}, {10, 55}, {46, 1836311903},
	} {
		got, err := fib(tc.n)
		if err != nil || got != tc.want {
			t.Errorf("fib(%d) = %d, %v; want %d, nil", tc.n, got, err, tc.want)
		}
	}
}

func TestFibLimits(t *testing.T) {
	last := 46
	want := int64(1836311903)
	if strconv.IntSize == 64 {
		last = 92
		want = 7540113804746346429
	}
	got, err := fib(last)
	if err != nil || int64(got) != want {
		t.Fatalf("fib(%d) = %d, %v; want %d, nil", last, got, err, want)
	}
	for _, n := range []int{-1, last + 1, int(^uint(0) >> 1)} {
		if _, err := fib(n); err == nil {
			t.Errorf("fib(%d): expected an error", n)
		}
	}
}
