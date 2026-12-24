package main

import (
	"embed"
	"fmt"
	"io"
)

//go:embed hello.txt
var fsys embed.FS

func main() {
	f, _ := fsys.Open("hello.txt")
	ra := f.(io.ReaderAt)
	buf := make([]byte, 4)
	for _, off := range []int64{0, 4, 6, 100} {
		n, err := ra.ReadAt(buf, off)
		fmt.Printf("ReadAt(off=%d) => n=%d %q err=%v\n", off, n, buf[:n], err)
	}
}
