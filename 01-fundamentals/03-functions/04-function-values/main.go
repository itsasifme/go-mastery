// Function values: pass a function to another function.
//
// A function is a value, like an int. You can store it in a variable and
// pass it as an argument. Its type is its signature: func(int) int means
// "takes an int, returns an int". Write the name without (), like
// studentDiscount. With () you'd call it and pass its result instead.
//
// A checkout works out the price to pay. The discount rule changes: none,
// students, or an Eid sale. checkout takes the rule as a function, so it
// never needs to change when a new rule is added.
//
// Note: a func variable that was never set is nil. Calling it panics, so
// check "if discount != nil" when it's optional.
//
// Real use:
//   - http.HandleFunc("/users", listUsers) passes your handler to net/http.
//   - strings.Map(unicode.ToUpper, s) and slices.SortFunc(s, cmp).
//   - a retry helper: retry(attempts, func() error { return callAPI() }).
//
// Run: go run ./01-fundamentals/03-functions/04-function-values
package main

import "fmt"

const (
	studentPercent = 10  // students get 10% off
	percentBase    = 100 // "percent" means "out of 100"
	eidSaleOff     = 200 // the Eid sale takes 200 Taka off
)

func main() {
	price := 1500

	checkout(price, noDiscount)
	checkout(price, studentDiscount)
	checkout(price, eidSale)

	rule := studentDiscount // a variable that holds a function
	fmt.Printf("rule is a %T\n", rule)
}

// checkout prints the price after discount, whatever the rule is.
func checkout(price int, discount func(price int) int) {
	fmt.Println("pay:", discount(price), "Taka")
}

// noDiscount returns the price as it is.
func noDiscount(price int) int {
	return price
}

// studentDiscount takes studentPercent off.
func studentDiscount(price int) int {
	return price - price*studentPercent/percentBase
}

// eidSale takes a fixed amount off.
func eidSale(price int) int {
	return price - eidSaleOff
}
