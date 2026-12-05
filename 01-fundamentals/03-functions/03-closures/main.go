// Closures: a function that remembers a variable.
//
// A function can be written inside another function, with no name. It can
// use the variables around it, and it keeps them alive after the outer
// function returns. That's called a closure. It keeps the variable itself,
// not a copy, so every call sees the latest value.
//
// A shop numbers its orders and its refunds separately. newIDMaker returns
// a function that makes the next ID. Each one has its own count variable,
// so the order IDs and refund IDs don't mix.
//
// Real use:
//   - an HTTP handler that remembers its database:
//     func listUsers(db *sql.DB) http.HandlerFunc { return func(w, r) {...} }.
//   - sort.Slice(users, func(i, j int) bool { ... }) uses the users around it.
//   - middleware that wraps a handler and remembers it.
//
// Run: go run ./01-fundamentals/03-functions/03-closures
package main

import "fmt"

func main() {
	nextOrder := newIDMaker("ORD")
	nextRefund := newIDMaker("REF")

	fmt.Println(nextOrder())
	fmt.Println(nextOrder())
	fmt.Println(nextRefund()) // its own count, so it starts at 1
	fmt.Println(nextOrder())
}

// newIDMaker returns a function that makes IDs like ORD-1, ORD-2. The
// returned closure keeps count, even after newIDMaker returns.
func newIDMaker(prefix string) func() string {
	count := 0
	return func() string {
		count++ // changes newIDMaker's count, not a copy
		return fmt.Sprintf("%s-%d", prefix, count)
	}
}
