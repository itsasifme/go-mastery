// Value receiver: a method that works on a copy of the struct.
//
// Area only reads length and breadth, so a value receiver is enough.
//
// Real use:
//   - read-only methods on small types, like Money.String() or
//     Point.Distance().
//   - methods on values that never change, like most of time.Time's
//     methods.
//
// Run: go run ./01-fundamentals/08-methods/01-value-receiver
package main

import "fmt"

// Rectangle has a length and a breadth.
type Rectangle struct {
	length, breadth int
}

// Area returns length times breadth. It only reads the fields, so a
// value receiver is enough.
func (rect Rectangle) Area() int {
	return rect.length * rect.breadth
}

func main() {
	rect := Rectangle{length: 10, breadth: 20}
	fmt.Println("rect:", rect, "area", rect.Area())
}
