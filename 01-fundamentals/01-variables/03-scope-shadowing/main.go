// Scope and shadowing: := inside a block can hide an outer variable.
//
// A variable exists only inside the { } block where it's declared. A new
// variable with the same name hides the outer one. That's shadowing.
// checkout books a courier for express orders inside an if block.
//
// Problem: "err := bookCourier()" makes a new err that only lives inside
// the if. The outer err stays nil, so the order looks placed with no
// courier. It compiles, and "go vet" says nothing.
//
// Fix: use "=" instead of ":=". Use the "fix:" line instead of the line
// above it.
//
// Real use:
//   - "if x, err := f(); err != nil" is fine when err is only used inside.
//
// Run: go run ./01-fundamentals/01-variables/03-scope-shadowing
package main

import (
	"errors"
	"fmt"
)

// errNoCourier is what bookCourier returns when every courier is busy.
var errNoCourier = errors.New("no courier free right now")

func main() {
	if err := checkout(true); err != nil {
		fmt.Println("checkout failed:", err)
		return
	}
	fmt.Println("order placed")
}

// checkout validates the cart, and books a courier for express orders. It
// returns the first error.
func checkout(express bool) error {
	err := validateCart() // outer err: nil, the cart is fine

	if express {
		err := bookCourier() // problem: a new err that hides the outer one
		// err = bookCourier() // fix: set the outer err
		fmt.Println("courier booked:", err == nil)
	}

	return err // the outer err
}

// validateCart pretends to check the cart. It always passes.
func validateCart() error {
	return nil
}

// bookCourier pretends to book a courier. Every courier is busy.
func bookCourier() error {
	return errNoCourier
}
