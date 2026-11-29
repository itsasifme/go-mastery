// Declaration: var, :=, and zero values.
//
// A shopping cart starts empty. "var name type" makes a variable set to
// its type's zero value: 0 for numbers, "" for strings, false for bools.
// Pointers, slices and maps start as nil. Each gets its own topic later.
//
// ":=" declares a variable and sets it in one step. Go works out the type
// from the value, so "price := 1250" is an int.
//
// Use var when the zero value is the right start, or outside functions.
// Use := inside functions when you already have the value.
//
// Try: move "store := ..." above func main. It won't compile: := only
// works inside functions. Package-level variables need var.
//
// Real use:
//   - "var total int", then add to it in a loop. No need for "= 0".
//   - "var mu sync.Mutex" or "var buf bytes.Buffer": their zero values are
//     ready to use.
//   - "user, err := loadUser(id)" in a handler: the types come from the
//     function.
//
// Run: go run ./01-fundamentals/01-variables/01-declaration
package main

import "fmt"

// currency is used by the whole program. It's a var, not a const, because
// a real app could read it from a config file at start. Package-level
// variables need var.
var currency = "BDT"

func main() {
	// var: every variable starts at its zero value.
	var itemCount int  // 0
	var weight float64 // 0
	var coupon string  // ""
	var giftWrap bool  // false
	fmt.Printf("itemCount=%d weight=%v coupon=%q giftWrap=%t\n", itemCount, weight, coupon, giftWrap)

	// :=: declare and set in one step. Go picks the type from the value.
	store := "Dhaka Books"
	price := 1250             // int
	bookWeight := 0.4         // float64
	name, qty := "Go book", 2 // two at once
	fmt.Printf("store=%T price=%T bookWeight=%T name=%T qty=%T\n", store, price, bookWeight, name, qty)

	// = changes a variable that already exists.
	itemCount = qty
	weight = bookWeight
	total := price * qty
	fmt.Println(store+":", itemCount, "x", name, "-", weight, "kg each -", total, currency)
}
