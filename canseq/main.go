package main

import (
	"fmt"
	"reflect"
)

func main() {
	for _, v := range []any{
		make(chan int),
		make(<-chan int),
		make(chan<- int),
		[]int{},
		10,
		func(func(int) bool) {},
	} {
		t := reflect.TypeOf(v)
		fmt.Printf("%-22v CanSeq=%v\n", t, t.CanSeq())
	}

	ch := make(chan<- int, 1)
	defer func() { fmt.Println("panic:", recover()) }()
	for v := range reflect.ValueOf(ch).Seq() {
		fmt.Println(v)
	}
}
