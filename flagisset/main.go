package main

import (
	"flag"
	"fmt"
)

func main() {
	fs := flag.NewFlagSet("demo", flag.ExitOnError)
	fs.Int("n", 0, "count")
	fs.String("name", "gopher", "name")
	fs.Bool("v", false, "verbose")
	fs.Parse([]string{"-n=0", "-v"})

	for f := range fs.All() {
		fmt.Printf("-%-5s value=%-7v default=%-7q IsSet=%v\n", f.Name, f.Value, f.DefValue, f.IsSet)
	}
}
