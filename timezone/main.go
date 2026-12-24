package main

import (
	"fmt"
	"time"
)

func main() {
	t0 := time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)
	for _, name := range []string{"Asia/Tokyo", "America/Sao_Paulo", "Asia/Kathmandu"} {
		loc, err := time.LoadLocation(name)
		if err != nil {
			panic(err)
		}
		s := t0.In(loc).Format(time.RFC1123)
		t, err := time.Parse(time.RFC1123, s)
		if err != nil {
			fmt.Printf("%-17s %s => %v\n", name, s, err)
			continue
		}
		fmt.Printf("%-17s %s => %v\n", name, s, t.Sub(t0))
	}
}
