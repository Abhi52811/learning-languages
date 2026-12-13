package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "all good")
	})
	mux.HandleFunc("/missing", func(w http.ResponseWriter, r *http.Request) {
		// http.Error sets the status code and writes the message.
		http.Error(w, "no such item", http.StatusNotFound)
	})
	mux.HandleFunc("/created", func(w http.ResponseWriter, r *http.Request) {
		// WriteHeader must come before any body is written.
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, "new item made")
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	// The last path is not registered, so the mux answers 404 itself.
	for _, path := range []string{"/ok", "/missing", "/created", "/unknown"} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			fmt.Println("error:", err)
			return
		}
		body, _ := io.ReadAll(resp.Body)
		// Closing the body frees the connection for reuse.
		resp.Body.Close()
		fmt.Printf("%s -> %d %q\n", path, resp.StatusCode, body)
	}
}
