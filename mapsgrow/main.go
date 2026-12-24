package main

import (
	"fmt"
	"maps"
	"runtime"
)

func allocs(f func()) (uint64, uint64) {
	var m1, m2 runtime.MemStats
	runtime.ReadMemStats(&m1)
	f()
	runtime.ReadMemStats(&m2)
	return m2.Mallocs - m1.Mallocs, m2.TotalAlloc - m1.TotalAlloc
}

func fill(m map[int]int, n int) {
	for i := range n {
		m[i] = i
	}
}

func main() {
	const n = 100_000

	n1, b1 := allocs(func() {
		m := map[int]int{}
		fill(m, n)
	})
	fmt.Printf("そのまま     : %4d 回, %8d bytes\n", n1, b1)

	n2, b2 := allocs(func() {
		m := map[int]int{}
		maps.Grow(m, n)
		fill(m, n)
	})
	fmt.Printf("maps.Grow    : %4d 回, %8d bytes\n", n2, b2)

	n3, b3 := allocs(func() {
		m := make(map[int]int, n)
		fill(m, n)
	})
	fmt.Printf("make(..., n) : %4d 回, %8d bytes\n", n3, b3)

	var nilmap map[int]int
	maps.Grow(nilmap, 0)
	fmt.Println("nil map に Grow(0) は OK")
	defer func() { fmt.Println("panic:", recover()) }()
	maps.Grow(nilmap, 1)
}
