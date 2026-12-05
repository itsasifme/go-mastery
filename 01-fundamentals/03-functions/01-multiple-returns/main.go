// Multiple returns: a function can give back more than one value.
//
// Most Go functions that can fail return a result and an error, like
// (int, error). Go has no exceptions, so this is how a function says "it
// didn't work". The caller checks err first, and only uses the result when
// err is nil. "_" throws a value away.
//
// A shop page shows how many of an item are left.
//
// Problem: showStockIgnoringError throws the error away with "_". The shop
// doesn't sell laptops, so stockOf returns 0 and an error. The page says
// "0 left", like laptops just sold out.
//
// Fix: showStock checks err first, and says the item isn't sold here.
// main runs both, so you can compare.
//
// Real use:
//   - "n, err := strconv.Atoi(s)", "data, err := os.ReadFile(path)" and
//     "rows, err := db.Query(...)": check err on the next line.
//   - "v, ok := m[key]": a second value that says if the first one is real.
//
// Run: go run ./01-fundamentals/03-functions/01-multiple-returns
package main

import (
	"errors"
	"fmt"
)

// errNotSold is what stockOf returns for an item the shop doesn't sell.
var errNotSold = errors.New("not sold here")

func main() {
	fmt.Println("problem, error thrown away:")
	showStockIgnoringError("book")
	showStockIgnoringError("laptop")

	fmt.Println("fix, error checked:")
	showStock("book")
	showStock("laptop")
}

// showStockIgnoringError prints the stock, but never looks at the error.
func showStockIgnoringError(item string) {
	left, _ := stockOf(item)
	fmt.Printf("  %s: %d left\n", item, left)
}

// showStock prints the stock, or why there is none.
func showStock(item string) {
	left, err := stockOf(item)
	if err != nil {
		fmt.Printf("  %s: %v\n", item, err)
		return
	}
	fmt.Printf("  %s: %d left\n", item, left)
}

// stockOf returns how many of item are left, or an error if the shop
// doesn't sell it.
func stockOf(item string) (int, error) {
	switch item {
	case "book":
		return 12, nil
	case "pen":
		return 40, nil
	}
	return 0, errNotSold
}
