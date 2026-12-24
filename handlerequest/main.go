package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("QUERY /search", func(w http.ResponseWriter, r *http.Request) {
		q, _ := io.ReadAll(r.Body)
		fmt.Fprintf(w, "%s で検索: %s\n", r.Method, q)
	})
	mux.HandleFunc("GET /boom", func(w http.ResponseWriter, r *http.Request) {
		panic("ぎゃー")
	})

	srv := &http.Server{Handler: mux, ErrorLog: log.New(io.Discard, "", 0)}

	for _, req := range []*http.Request{
		httptest.NewRequest(http.MethodQuery, "/search", strings.NewReader(`name = "mattn"`)),
		httptest.NewRequest(http.MethodGet, "/search", nil),
		httptest.NewRequest(http.MethodOptions, "*", nil),
		httptest.NewRequest(http.MethodGet, "/boom", nil),
	} {
		rec := httptest.NewRecorder()
		err := srv.HandleRequest(rec, req)
		fmt.Printf("%s %s => %d %q err=%v\n", req.Method, req.RequestURI, rec.Code, rec.Body.String(), err)
	}
}
