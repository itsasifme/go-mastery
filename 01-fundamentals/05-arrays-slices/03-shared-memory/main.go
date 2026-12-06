// Shared memory: slicing a slice doesn't copy it. Both share one array.
//
// orders[:pageSize] is a new slice, but it looks at the same array as
// orders. Change an item in one, and the other sees it.
//
// It gets worse with append. The page has len pageSize, but its cap goes
// to the end of orders. So append on the page doesn't make a new array.
// It writes into the next slot of orders and overwrites an order.
//
// main runs both, so you can compare.
//
// Problem: firstPageShared appends a "coupon" line to the page. It
// overwrites the next real order in orders.
//
// Fix: firstPageCopy copies the page into its own slice first, with make
// and the built-in copy. Now append can't reach orders.
//
// Try: in firstPageShared, slice with orders[:pageSize:pageSize]. The third
// number sets cap, so append has to make a new array. orders stays safe.
//
// Note: slices.Clone(page) does the same copy in one call (see
// 04-slices-package).
//
// Real use:
//   - paging a result: return rows[:limit] and the caller appends to it.
//   - keeping a small part of a big buffer, like line := buf[:n]. The whole
//     buf stays in memory until you copy line out.
//   - bytes.Buffer.Bytes() shares the buffer's memory, so copy it before the
//     next write.
//
// Run: go run ./01-fundamentals/05-arrays-slices/03-shared-memory
package main

import "fmt"

const pageSize = 2

func main() {
	orders := []string{"order-1", "order-2", "order-3", "order-4"}
	page := firstPageShared(orders)
	fmt.Println("shared page:", page)
	fmt.Println("orders:     ", orders, "(order-3 is gone)")

	orders = []string{"order-1", "order-2", "order-3", "order-4"}
	page = firstPageCopy(orders)
	fmt.Println("copied page:", page)
	fmt.Println("orders:     ", orders, "(safe)")
}

// firstPageShared returns the first page with a coupon line added. The page
// shares the array of orders, so append writes into orders.
func firstPageShared(orders []string) []string {
	page := orders[:pageSize]
	fmt.Printf("page len=%d cap=%d\n", len(page), cap(page))
	return append(page, "coupon")
}

// firstPageCopy returns the first page with a coupon line added. The page
// is a copy, so orders is never touched.
func firstPageCopy(orders []string) []string {
	page := make([]string, pageSize)
	copy(page, orders[:pageSize])
	return append(page, "coupon")
}
