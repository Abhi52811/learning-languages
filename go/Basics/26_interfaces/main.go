package main

import (
	"fmt"
	"math"
)

// ---- an interface is a set of method signatures - a CONTRACT, no implementation ----
// any type that has all these methods automatically satisfies the interface - no "implements"
// keyword needed, unlike Java/C#. This is called "structural typing" / implicit satisfaction.
type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64      { return r.Width * r.Height }
func (r Rectangle) Perimeter() float64 { return 2 * (r.Width + r.Height) }

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64      { return math.Pi * c.Radius * c.Radius }
func (c Circle) Perimeter() float64 { return 2 * math.Pi * c.Radius }

func main() {
	// ---- a variable of an interface type can hold ANY value satisfying it ----
	fmt.Println("---- basic interface usage ----")
	var s Shape
	s = Rectangle{Width: 3, Height: 4}
	fmt.Println("rectangle area:", s.Area())
	s = Circle{Radius: 2}
	fmt.Println("circle area:", s.Area())

	// ---- polymorphism: one function works on ANY type satisfying Shape ----
	fmt.Println("---- polymorphism via a shared interface ----")
	shapes := []Shape{
		Rectangle{Width: 2, Height: 5},
		Circle{Radius: 3},
	}
	for _, shape := range shapes {
		describeShape(shape)
	}

	// ---- interfaces are satisfied IMPLICITLY - no "implements Shape" declaration needed ----
	// Rectangle and Circle never mention "Shape" anywhere in their own definitions
	fmt.Println("---- implicit satisfaction (structural typing) ----")
	fmt.Println("Rectangle satisfies Shape just by having Area() and Perimeter() methods")

	// ---- the empty interface: interface{} (or "any" in modern Go) - satisfied by EVERY type ----
	fmt.Println("---- empty interface / any ----")
	var anything any
	anything = 42
	fmt.Println(anything)
	anything = "hello"
	fmt.Println(anything)

	// ---- type assertions and type switches on interface values ----
	fmt.Println("---- type switch over interface values ----")
	printType(42)
	printType("go")
	printType(Rectangle{Width: 1, Height: 1})

	// ---- interfaces can be SMALL and COMPOSED from other interfaces ----
	// Go favors many small interfaces over one large one ("interface segregation")
	fmt.Println("---- composed interfaces ----")
	var rw ReadWriter = &Buffer{}
	rw.Write("hello ")
	rw.Write("world")
	fmt.Println(rw.Read())

	// ---- the standard library's most famous interface: fmt.Stringer ----
	// if a type implements String() string, fmt automatically uses it for printing
	fmt.Println("---- fmt.Stringer: customizing how a type prints ----")
	p := Point{X: 1, Y: 2}
	fmt.Println(p) // calls p.String() automatically, NOT the default {1 2} struct format

	// ---- nil interface vs interface holding a nil pointer: a classic Go gotcha ----
	fmt.Println("---- nil interface gotcha ----")
	var errShape Shape
	fmt.Println("errShape == nil:", errShape == nil) // true - truly nil, nothing assigned

	var rp *Rectangle // a nil *Rectangle pointer
	var s2 Shape = rp // s2 now holds a NON-nil interface, wrapping a nil *Rectangle
	fmt.Println("s2 == nil:", s2 == nil)
	// why: an interface value is (type, value) - here type=*Rectangle, value=nil
	// the interface itself is NOT nil, even though the underlying pointer is

	// ---- accepting interfaces as function parameters: the idiomatic Go style ----
	// "accept interfaces, return structs" - keeps functions flexible, callers concrete
	fmt.Println("---- accepting an interface parameter ----")
	totalArea := sumAreas(shapes)
	fmt.Printf("total area: %.2f\n", totalArea)
}

func describeShape(s Shape) {
	fmt.Printf("area=%.2f perimeter=%.2f\n", s.Area(), s.Perimeter())
}

func printType(v any) {
	switch x := v.(type) {
	case int:
		fmt.Println("int:", x)
	case string:
		fmt.Println("string:", x)
	case Shape:
		fmt.Println("some Shape with area:", x.Area())
	default:
		fmt.Printf("unhandled type: %T\n", x)
	}
}

// small, single-purpose interfaces, meant to be combined
type Reader interface {
	Read() string
}

type Writer interface {
	Write(s string)
}

// interface composition: ReadWriter requires everything from both Reader and Writer
type ReadWriter interface {
	Reader
	Writer
}

type Buffer struct {
	content string
}

func (b *Buffer) Write(s string) { b.content += s }
func (b *Buffer) Read() string   { return b.content }

type Point struct {
	X, Y int
}

// implementing String() string satisfies fmt.Stringer - fmt detects and uses it automatically
func (p Point) String() string {
	return fmt.Sprintf("Point(%d, %d)", p.X, p.Y)
}

func sumAreas(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		total += s.Area()
	}
	return total
}
