// Pointers: a pointer holds the address of a value, not the value itself.
//
// ptr := &value stores the address of value. *ptr reads or changes the
// value at that address. Changing *ptr changes value too. The address
// stays the same. Pointers to structs work the same way.
//
// Real use:
//   - functions that must change their argument, like
//     json.Unmarshal(data, &user) filling in a struct.
//   - passing big structs as *T, so they aren't copied on every call.
//   - optional fields: a *string in a JSON or database struct is nil when
//     the value is missing.
//
// Run: go run ./01-fundamentals/04-pointers/01-basic
package main

import "fmt"

// Person is a small struct to point at.
type Person struct {
	name string
	age  int
}

func main() {
	value := 10
	ptr := &value // the same as: var ptr *int = &value
	fmt.Printf("value=%d  ptr=%p  *ptr=%d\n", value, ptr, *ptr)

	// Change the value through the pointer. value changes too, because
	// ptr points at it. The address stays the same.
	*ptr = 20
	fmt.Printf("value=%d  ptr=%p  *ptr=%d\n", value, ptr, *ptr)

	person := Person{name: "John", age: 25}
	personPtr := &person
	fmt.Printf("person=%v  personPtr=%p\n", person, personPtr)

	// Go lets you write personPtr.age instead of (*personPtr).age.
	personPtr.age = 30
	fmt.Printf("person=%v  personPtr=%p\n", person, personPtr)
}
