package main

import (
	"fmt"

	"github.com/Abhi52811/learning-go/Basics/39_packages/geometry"
)

func main() {
	r := geometry.NewRectangle(3, 4)
	fmt.Printf("area: %.1f %s\n", r.Area(), geometry.Unit)
	fmt.Printf("perimeter: %.1f %s\n", r.Perimeter(), geometry.Unit)
	fmt.Println("id:", r.ID())

	r2 := geometry.NewRectangle(1, 1)
	fmt.Println("second id:", r2.ID())

	// r.id = 5 does not compile: id is unexported in package geometry.
	// A zero value built outside the package has no id, but its fields are still exported.
	var zero geometry.Rectangle
	fmt.Println("zero area:", zero.Area())
}
