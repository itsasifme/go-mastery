// Arrays: a fixed-size list, copied when you assign it or pass it.
//
// [daysInWeek]int is an array of daysInWeek ints. The size is part of the
// type, so [7]int and [8]int are different types. It never grows or shrinks.
//
// An array is a value, like an int. "backup := sales" copies every number.
// Changing backup doesn't touch sales. Two arrays of the same type can be
// compared with ==. It checks every item.
//
// Problem: passing an array to a function copies it too. addBonus changes
// its own copy, so sales doesn't change.
//
// Fix: pass a pointer (see pointers/01-basic). addBonusInPlace takes
// *[daysInWeek]int, so it changes sales itself. main runs both, so you can
// compare.
//
// Note: you'll rarely use arrays directly. Slices are what you use most of
// the time (see 02-slice-basics). But every slice has an array behind it.
//
// Real use:
//   - fixed-size data where the size matters, like sha256.Sum256(data)
//     returning a [32]byte.
//   - an array as a map key, like map[[2]int]bool for grid cells.
//   - a small lookup table, like [daysInWeek]string for day names.
//
// Run: go run ./01-fundamentals/05-arrays-slices/01-arrays
package main

import "fmt"

const (
	daysInWeek = 7
	bonus      = 100 // added to every day's sales
)

func main() {
	// Sales for each day of the week, in Taka. Days not listed start at 0.
	sales := [daysInWeek]int{1200, 950, 1800}
	fmt.Println("sales: ", sales, "len:", len(sales))

	backup := sales // copies every item
	backup[0] = 0
	fmt.Println("backup:", backup)
	fmt.Println("sales: ", sales, "(not changed)")

	addBonus(sales)
	fmt.Println("problem, addBonus:   ", sales, "(still not changed)")

	fmt.Println("sales == backup:", sales == backup)
	backup[0] = sales[0]
	fmt.Println("after fixing backup[0]:", sales == backup)

	addBonusInPlace(&sales)
	fmt.Println("fix, addBonusInPlace:", sales, "(changed)")
}

// addBonus adds a bonus to every day. It gets a copy of the array.
func addBonus(days [daysInWeek]int) {
	for i := range days {
		days[i] += bonus
	}
	fmt.Println("inside addBonus:", days)
}

// addBonusInPlace adds a bonus to every day. It gets a pointer, so it
// changes the caller's array.
func addBonusInPlace(days *[daysInWeek]int) {
	for i := range days {
		days[i] += bonus
	}
}
