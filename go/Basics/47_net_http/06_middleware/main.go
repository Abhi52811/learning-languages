package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

// logging wraps any handler and runs extra code before it.
func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("middleware saw:", r.Method, r.URL.Path)
		// Hands the request on to the wrapped handler.
		next.ServeHTTP(w, r)
	})
}

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "hello from handler")
}

func main() {
	mux := http.NewServeMux()
	// The handler is wrapped by logging before it is registered.
	mux.Handle("/hello", logging(http.HandlerFunc(hello)))

	srv := httptest.NewServer(mux)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/hello")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Println(resp.StatusCode, string(body))
}
