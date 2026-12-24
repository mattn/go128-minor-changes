package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"time"
)

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	defer srv.Close()

	tr := &http.Transport{}
	req, _ := http.NewRequest(http.MethodGet, srv.URL, nil)

	time.AfterFunc(100*time.Millisecond, func() {
		tr.CancelRequest(req) // Deprecated な API をわざと使う
	})

	start := time.Now()
	_, err := tr.RoundTrip(req)
	fmt.Printf("%v 後に戻った: %v\n", time.Since(start).Round(100*time.Millisecond), err)

	// 今のやり方
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	req, _ = http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)
	start = time.Now()
	_, err = tr.RoundTrip(req)
	fmt.Printf("%v 後に戻った: %v\n", time.Since(start).Round(100*time.Millisecond), err)
}
