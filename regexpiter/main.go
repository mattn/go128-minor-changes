package main

import (
	"fmt"
	"regexp"
	"runtime"
	"strings"
)

func allocated(f func()) uint64 {
	var m1, m2 runtime.MemStats
	runtime.ReadMemStats(&m1)
	f()
	runtime.ReadMemStats(&m2)
	return m2.TotalAlloc - m1.TotalAlloc
}

func main() {
	re := regexp.MustCompile(`(\w+)@(\w+)\.example`)
	text := "mattn@foo.example, gopher@bar.example, rob@baz.example"

	for m := range re.AllStringSubmatch(text) {
		fmt.Println(m[1], "at", m[2])
	}
	for s := range regexp.MustCompile(`\s*,\s*`).SplitSeq(text) {
		fmt.Printf("%q\n", s)
	}

	// 100 万件マッチする文字列から最初の 1 件だけ欲しい
	big := strings.Repeat("gopher@go.example ", 1_000_000)

	var first string
	fmt.Println("FindAllString:", allocated(func() {
		first = re.FindAllString(big, -1)[0]
	}), "bytes", first)
	fmt.Println("AllString    :", allocated(func() {
		for s := range re.AllString(big) {
			first = s
			break
		}
	}), "bytes", first)
}
