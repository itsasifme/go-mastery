// Function field: a struct field can hold a function.
//
// Shape's area field holds a function. s.area(s.length, s.breadth) calls
// it. Put a different function in, and the same struct works out a
// different area.
//
// Real use:
//   - hooks and callbacks, like http.Server's ConnState or
//     http.Transport's Proxy field.
//   - changing what code does in tests. A Clock struct has a Now func
//     field, and a test puts in one that returns a fixed time.
//
// Run: go run ./01-fundamentals/07-structs/02-function-field
package main

import "fmt"

// AreaFunc is a function type. It takes a length and a breadth and
// returns the area.
type AreaFunc func(length, breadth int) int

// Shape holds a size, and a function that works out its area.
type Shape struct {
	length  int
	breadth int
	area    AreaFunc // a field that holds a function
}

func main() {
	rect := Shape{length: 10, breadth: 20, area: rectangleArea}
	triangle := Shape{length: 10, breadth: 20, area: triangleArea}

	fmt.Println("rectangle area:", rect.area(rect.length, rect.breadth))
	fmt.Println("triangle area: ", triangle.area(triangle.length, triangle.breadth))
}

// rectangleArea multiplies the two sides.
func rectangleArea(length, breadth int) int {
	return length * breadth
}

// triangleArea is half the base times the height.
func triangleArea(base, height int) int {
	return base * height / 2
}
