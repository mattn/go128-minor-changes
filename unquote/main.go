package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Printf("コンパイラ   '\\xff' => %q\n", string('\xff'))
	for _, lit := range []string{`'\xff'`, `'\377'`, `'ÿ'`, `"\xff"`} {
		s, err := strconv.Unquote(lit)
		fmt.Printf("Unquote(%s) => %q (% x) %v\n", lit, s, s, err)
	}
}
