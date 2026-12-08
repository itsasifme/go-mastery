// Struct fields: group related values and read or change them by name.
//
// Rectangle{length: 22, breadth: 12} sets the fields by name. rect.length
// reads a field, and rect.breadth = 15 changes one.
//
// Note: Rectangle{22, 12} also works, with the values in field order. But
// adding a field later breaks it, so set fields by name.
//
// Real use:
//   - describing your data: a User, an Order, a Config loaded at startup.
//   - request and response bodies in an HTTP API.
//
// Run: go run ./01-fundamentals/07-structs/01-basic-fields
package main

import "fmt"

// Rectangle has a length and a breadth.
type Rectangle struct {
	length  int
	breadth int
}

func main() {
	rect := Rectangle{length: 22, breadth: 12}
	fmt.Println("length:", rect.length)

	rect.breadth = 15 // change one field
	fmt.Println("breadth:", rect.breadth)

	fmt.Println("area:", rect.length*rect.breadth)
	fmt.Printf("rect: %+v\n", rect) // %+v prints the field names too
}
