// Variadic: a function that takes any number of arguments.
//
// "prices ...int" as the last parameter means "zero or more ints". Inside
// the function, prices is a slice: a list of ints you can loop over with
// range (slices get their own topic later).
//
// A cart adds up its prices. It can be empty, have one item, or many.
// When the prices are already in a slice, add "..." after it to pass each
// one as its own argument: total(cart...).
//
// Try: call total(cart) without the "...". It won't compile: a slice of
// ints isn't an int.
//
// Real use:
//   - fmt.Println(a ...any) and fmt.Printf(format string, a ...any).
//   - append(s, items...) adds every item of one slice to another.
//   - errors.Join(errs...) and options like grpc.Dial(addr, opts...).
//
// Run: go run ./01-fundamentals/03-functions/02-variadic
package main

import "fmt"

func main() {
	fmt.Println("empty cart:", total())
	fmt.Println("one item:  ", total(1250))
	fmt.Println("three:     ", total(1250, 300, 99))

	cart := []int{450, 80} // prices already in a slice
	fmt.Println("from slice:", total(cart...))
}

// total adds up any number of prices.
func total(prices ...int) int {
	sum := 0
	for _, p := range prices {
		sum += p
	}
	return sum
}
