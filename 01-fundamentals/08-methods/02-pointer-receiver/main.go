// Pointer receiver: a method that changes the original struct.
//
// ChangeLength has a *Rectangle receiver, so it changes rect itself, not
// a copy. Go takes &rect for you when you call rect.ChangeLength(20).
//
// Real use:
//   - methods that update state, like account.Deposit(amount) or
//     cache.Set(key, value).
//   - any struct that holds a sync.Mutex: copying it breaks the lock, so
//     its methods must use a pointer receiver.
//
// Run: go run ./01-fundamentals/08-methods/02-pointer-receiver
package main

import "fmt"

// Rectangle has a length and a breadth.
type Rectangle struct {
	length, breadth int
}

// ChangeLength sets a new length. The pointer receiver means it changes
// the caller's Rectangle, not a copy.
func (rect *Rectangle) ChangeLength(length int) {
	rect.length = length
}

// Area returns length times breadth. It only reads, so a value receiver
// is enough.
func (rect Rectangle) Area() int {
	return rect.length * rect.breadth
}

func main() {
	rect := Rectangle{length: 10, breadth: 20}
	fmt.Println("before:", rect, "area", rect.Area())

	rect.ChangeLength(20) // Go passes &rect for you
	fmt.Println("after: ", rect, "area", rect.Area())
}
