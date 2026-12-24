package main

import (
	"fmt"
	"math"
)

//go:noinline
func naive(x, y, z float32) float32 { return x*y + z }

//go:noinline
func viaFMA64(x, y, z float32) float32 {
	return float32(math.FMA(float64(x), float64(y), float64(z)))
}

//go:noinline
func fma32(x, y, z float32) float32 { return math.FMA32(x, y, z) }

func show(x, y, z float32) {
	fmt.Printf("x*y + z            = %-13v (%x)\n", naive(x, y, z), naive(x, y, z))
	fmt.Printf("float32(math.FMA)  = %-13v (%x)\n", viaFMA64(x, y, z), viaFMA64(x, y, z))
	fmt.Printf("math.FMA32         = %-13v (%x)\n", fma32(x, y, z), fma32(x, y, z))
}

func main() {
	x := float32(1 + 0x1p-12)

	fmt.Println("z = -(1+2^-11)")
	show(x, x, -(1 + 0x1p-11))

	fmt.Println("z = 2^-60")
	show(x, x, 0x1p-60)
}
