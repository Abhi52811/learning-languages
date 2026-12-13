package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"time"
)

// slow takes 200ms, but stops early if the client goes away.
func slow(w http.ResponseWriter, r *http.Request) {
	// Waits for whichever comes first: 200ms passing, or the client cancelling.
	select {
	case <-time.After(200 * time.Millisecond):
		fmt.Fprint(w, "finished")
	case <-r.Context().Done():
		fmt.Println("server: client gave up")
	}
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(slow))
	defer srv.Close()

	fmt.Println("---- client timeout too short ----")
	// Client.Timeout covers the whole request, including reading the body.
	client := &http.Client{Timeout: 50 * time.Millisecond}
	_, err := client.Get(srv.URL)
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		fmt.Println("timed out: true")
	} else {
		fmt.Println("timed out: false, err:", err)
	}

	fmt.Println("---- client timeout long enough ----")
	client = &http.Client{Timeout: time.Second}
	resp, err := client.Get(srv.URL)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	fmt.Println(resp.StatusCode, string(body))
}
