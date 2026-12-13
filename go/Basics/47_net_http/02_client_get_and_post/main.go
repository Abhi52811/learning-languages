package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
)

// echo answers GET with a fixed text and POST with the body it received.
// Runs in its own goroutine, once per incoming request.
func echo(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		// Request body is a stream; read it once here.
		body, _ := io.ReadAll(r.Body)
		fmt.Fprintf(w, "posted: %s", body)
		return
	}
	fmt.Fprint(w, "got GET")
}

// do sends a request and returns the status code and body.
func do(req *http.Request) (int, string, error) {
	// Sends over the network to the test server and waits for the reply.
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, "", err
	}
	// Must close the body or the connection is not reused.
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body), err
}

func main() {
	// Starts a local server on a random free port; srv.URL holds its address.
	srv := httptest.NewServer(http.HandlerFunc(echo))
	defer srv.Close()

	fmt.Println("---- GET ----")
	req, err := http.NewRequest(http.MethodGet, srv.URL, nil)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	code, body, err := do(req)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(code, body)

	fmt.Println("---- POST with body and header ----")
	req, err = http.NewRequest(http.MethodPost, srv.URL, strings.NewReader("hi there"))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	// Headers are set on the request before it is sent.
	req.Header.Set("Content-Type", "text/plain")
	code, body, err = do(req)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(code, body)
}
