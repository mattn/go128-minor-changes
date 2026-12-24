package main

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math"
)

func try(name string, f func() int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%-6s panic: %v\n", name, r)
		}
	}()
	fmt.Printf("%-6s %d\n", name, f())
}

func main() {
	n := math.MaxInt/2 + 1
	try("hex", func() int { return hex.EncodedLen(n) })
	try("base64", func() int { return base64.StdEncoding.EncodedLen(math.MaxInt - 1) })
}
