// slices package: sort, search and copy slices with ready-made functions.
//
// The slices package (Go 1.21+) has the loops you'd write again and again:
//   - slices.Contains and slices.Index look for a value.
//   - slices.Sort puts items in order. It changes the slice in place.
//   - slices.BinarySearch finds a value fast, but only in a sorted slice.
//   - slices.Max and slices.Min give the biggest and smallest item.
//   - slices.Clone makes a copy that shares nothing (see 03-shared-memory).
//
// A shop has a list of product prices. It keeps the original order for the
// menu, and works on a sorted copy for searching.
//
// Try: call slices.BinarySearch on prices instead of sorted. It says 300
// isn't there, because prices isn't sorted.
//
// Note: slices.Max panics on an empty slice. Check len first when the slice
// can be empty.
//
// Real use:
//   - slices.Contains(allowedRoles, user.Role) for a permission check.
//   - slices.SortFunc(users, func(a, b User) int { ... }) to sort by a field.
//   - slices.Equal(got, want) in tests.
//
// Run: go run ./01-fundamentals/05-arrays-slices/04-slices-package
package main

import (
	"fmt"
	"slices"
)

func main() {
	prices := []int{450, 120, 980, 300, 75} // in menu order

	fmt.Println("has 300?    ", slices.Contains(prices, 300))
	fmt.Println("index of 980:", slices.Index(prices, 980))
	fmt.Println("index of 999:", slices.Index(prices, 999), "(-1 = not found)")

	sorted := slices.Clone(prices)
	slices.Sort(sorted)
	fmt.Println("sorted:", sorted)
	fmt.Println("menu:  ", prices, "(original order kept)")

	i, found := slices.BinarySearch(sorted, 300)
	fmt.Println("300 in sorted:", found, "at index", i)

	fmt.Println("cheapest:", slices.Min(prices), "most expensive:", slices.Max(prices))
}
