package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
)

// info prints parts of the incoming request.
func info(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "method=%s path=%s query=%s client=%s",
		r.Method, r.URL.Path, r.URL.RawQuery, r.Header.Get("X-Client"))
}

// form reads a value from a POST form body.
func form(w http.ResponseWriter, r *http.Request) {
	// FormValue reads the body for POST and the URL query for GET.
	fmt.Fprintf(w, "name=%s", r.FormValue("name"))
}

// do sends a request and returns the status code and body.
func do(req *http.Request) (int, string, error) {
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return resp.StatusCode, string(body), err
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/info", info)
	mux.HandleFunc("/form", form)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	fmt.Println("---- method, path, query, header ----")
	// Everything after ? in the URL is the raw query, here x=1.
	req, err := http.NewRequest(http.MethodGet, srv.URL+"/info?x=1", nil)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	req.Header.Set("X-Client", "demo")
	code, body, err := do(req)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(code, body)

	fmt.Println("---- form body ----")
	// url.Values encodes key=value pairs for a form.
	data := url.Values{"name": {"Ann"}}
	req, err = http.NewRequest(http.MethodPost, srv.URL+"/form", strings.NewReader(data.Encode()))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	code, body, err = do(req)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(code, body)
}
