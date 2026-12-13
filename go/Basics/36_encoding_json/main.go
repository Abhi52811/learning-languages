package main

import (
	"encoding/json"
	"fmt"
)

type Address struct {
	City string `json:"city"`
	Zip  string `json:"zip,omitempty"`
}

type User struct {
	ID       int      `json:"id"`
	Name     string   `json:"name"`
	Email    string   `json:"email,omitempty"`
	Password string   `json:"-"`
	Tags     []string `json:"tags"`
	Address  *Address `json:"address,omitempty"`
	internal string   // unexported fields are never encoded
}

func main() {
	// 1. Marshal: Go struct to JSON. Tags control names, omitting, and skipping.
	u := User{ID: 1, Name: "Ann", Password: "secret", Tags: []string{"admin"}, Address: &Address{City: "Pune"}, internal: "x"}
	data, err := json.Marshal(u)
	fmt.Println(string(data), err)

	// A nil slice becomes null, not [].
	empty := User{ID: 2, Name: "Bo"}
	data, _ = json.Marshal(empty)
	fmt.Println(string(data))

	pretty, _ := json.MarshalIndent(Address{City: "Delhi", Zip: "110001"}, "", "  ")
	fmt.Println(string(pretty))

	// 2. Unmarshal: JSON to Go struct. Pass a pointer. Unknown keys are ignored.
	input := `{"id": 7, "name": "Cy", "tags": ["a", "b"], "extra": true}`
	var got User
	err = json.Unmarshal([]byte(input), &got)
	fmt.Printf("%+v %v\n", got, err)

	// 3. Unmarshal into a map: numbers become float64.
	var m map[string]any
	json.Unmarshal([]byte(`{"n": 3, "ok": true, "list": [1, "x"]}`), &m)
	fmt.Println("n:", m["n"], "type:", fmt.Sprintf("%T", m["n"]), "ok:", m["ok"])

	// 4. Errors: type mismatch and malformed JSON.
	err = json.Unmarshal([]byte(`{"id": "not a number"}`), &got)
	fmt.Println("type error:", err)
	err = json.Unmarshal([]byte(`{bad}`), &got)
	fmt.Println("syntax error:", err)

	// 5. Slices of structs work the same way.
	var addresses []Address
	json.Unmarshal([]byte(`[{"city": "A"}, {"city": "B", "zip": "9"}]`), &addresses)
	fmt.Println(len(addresses), addresses)
}
