package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
)

type Item struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// items replies with a JSON array and sets the Content-Type header.
func items(w http.ResponseWriter, r *http.Request) {
	// Tells the client the body is JSON, not plain text.
	w.Header().Set("Content-Type", "application/json")
	// Turns the Go slice into JSON text and writes it to w.
	json.NewEncoder(w).Encode([]Item{{ID: 1, Name: "pen"}, {ID: 2, Name: "book"}})
}

func main() {
	srv := httptest.NewServer(http.HandlerFunc(items))
	defer srv.Close()

	resp, err := http.Get(srv.URL)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer resp.Body.Close()

	fmt.Println("content type:", resp.Header.Get("Content-Type"))

	// Decode the JSON body into a slice of structs.
	var got []Item
	if err := json.NewDecoder(resp.Body).Decode(&got); err != nil {
		fmt.Println("error:", err)
		return
	}
	for _, it := range got {
		// %+v also prints the field names, such as ID:1.
		fmt.Printf("%+v\n", it)
	}
}
