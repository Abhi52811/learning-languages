package main

import (
	"fmt"
	"reflect"
)

type User struct {
	Name string `json:"name" validate:"required"`
	Age  int    `json:"age"`
}

func main() {
	fmt.Println("---- inspect a type ----")
	u := User{Name: "Ann", Age: 30}
	t := reflect.TypeOf(u)
	v := reflect.ValueOf(u)
	fmt.Println("type:", t.Name(), "kind:", t.Kind())

	fmt.Println("---- loop over fields and tags ----")
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		fmt.Printf("field %s type=%s value=%v json=%q\n",
			f.Name, f.Type, v.Field(i).Interface(), f.Tag.Get("json"))
	}
	fmt.Println("validate tag:", t.Field(0).Tag.Get("validate"))

	fmt.Println("---- change a value through a pointer ----")
	// Elem() gives the struct behind the pointer, which can be set.
	pv := reflect.ValueOf(&u).Elem()
	pv.Field(1).SetInt(31)
	fmt.Println("age now:", u.Age)

	fmt.Println("---- kind of a basic value ----")
	fmt.Println(reflect.TypeOf(3.14).Kind() == reflect.Float64)
}
