package geometry

// Perimeter is in a second file, but it belongs to the same package.
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}
