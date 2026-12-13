package geometry

import "fmt"

// Unit is exported, so other packages can read it.
const Unit = "cm"

// Rectangle is exported; its fields Width and Height are exported too.
type Rectangle struct {
	Width, Height float64
	id            int // unexported: only this package can set it
}

var counter int

func init() {
	fmt.Println("geometry package initialized")
}

// NewRectangle is the only way outside code can set the unexported id.
func NewRectangle(w, h float64) Rectangle {
	return Rectangle{Width: w, Height: h, id: nextID()}
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) ID() int {
	return r.id
}

// nextID is unexported: callers outside geometry cannot call it.
func nextID() int {
	counter++
	return counter
}
