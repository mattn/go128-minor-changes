package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	os.Setenv("HTTP_PROXY", "http://UPPER:8080")
	os.Setenv("http_proxy", "http://lower:8080")

	req, _ := http.NewRequest(http.MethodGet, "http://example.com/", nil)
	u, err := http.ProxyFromEnvironment(req)
	fmt.Println(u, err)
}
