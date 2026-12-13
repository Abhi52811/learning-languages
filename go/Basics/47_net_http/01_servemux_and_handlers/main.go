package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

// hello replies with a greeting using the "name" query parameter.
func hello(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "stranger"
	}
	fmt.Fprintf(w, "hello, %s", name)
}

// get fetches a URL and returns the status code and body.
func get(url string) (int, string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, "", err
	}
	return resp.StatusCode, string(body), nil
}

func main() {
	// The mux sends each URL path to the matching handler.
	mux := http.NewServeMux()
	mux.HandleFunc("/hello", hello)

	fmt.Println("---- handler through a test server ----")
	// httptest picks a free local port and is closed when main ends.
	srv := httptest.NewServer(mux)
	defer srv.Close()

	code, body, err := get(srv.URL + "/hello?name=Ann")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(code, body)

	fmt.Println("---- no query parameter ----")
	code, body, err = get(srv.URL + "/hello")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(code, body)
}
