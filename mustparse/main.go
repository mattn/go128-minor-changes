package main

import (
	"fmt"
	"net/url"
)

func try(s string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%q => panic: %v\n", s, r)
		}
	}()
	u := url.MustParse(s)
	fmt.Printf("%q => scheme=%q opaque=%q host=%q path=%q\n", s, u.Scheme, u.Opaque, u.Host, u.Path)
}

func main() {
	for _, s := range []string{
		"https://example.com/",
		"",
		"こんにちは",
		"htps:/example.com",
		"example.com:8080",
		"localhost:8080",
		"http://example.com/%zz",
		":8080",
		" https://example.com/",
		"http://[::1",
	} {
		try(s)
	}
}
