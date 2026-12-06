// Slice basics: a list that can grow, with len, cap, append and make.
//
// []string is a slice of strings. No size in the brackets. A slice looks
// at an array behind it. len is how many items it has now. cap is how many
// fit in that array before Go needs a bigger one.
//
// append adds items and returns the new slice. When cap is full, append
// makes a bigger array, copies the items over and returns a slice that
// looks at the new array. That's why you always write s = append(s, ...).
//
// A nil slice (var s []string) has len 0 and works with append and range.
// You don't need to make it first.
//
// make([]string, 0, n) starts empty but with room for n items. When you
// know the size up front, it saves append from making new arrays again
// and again.
//
// Try: change the cart loop to "append(cart, item)" without "cart =". It
// won't compile: Go makes you use the result of append.
//
// Real use:
//   - collect rows: for rows.Next() { users = append(users, u) }.
//   - make([]Order, 0, len(ids)) before filling a result from a known list.
//   - strings.Split(line, ",") and os.Args both give you a slice.
//
// Run: go run ./01-fundamentals/05-arrays-slices/02-slice-basics
package main

import "fmt"

const previewCount = 2 // how many items to show as a preview

func main() {
	var cart []string // nil slice: ready to use
	fmt.Println("empty cart:", cart, "len:", len(cart), "nil:", cart == nil)

	for _, item := range []string{"rice", "lentils", "oil", "tea", "sugar"} {
		cart = append(cart, item)
		fmt.Printf("added %-7s len=%d cap=%d\n", item, len(cart), cap(cart))
	}

	fmt.Println("first item:", cart[0])
	fmt.Println("last item: ", cart[len(cart)-1])
	fmt.Println("preview:   ", cart[:previewCount]) // up to index previewCount, not including it

	ids := []int{101, 102, 103}
	fmt.Println("receipts:", receipts(ids))
}

// receipts makes one receipt name per order ID. It knows the final size,
// so it sets cap up front and append never needs a bigger array.
func receipts(ids []int) []string {
	names := make([]string, 0, len(ids))
	for _, id := range ids {
		names = append(names, fmt.Sprintf("receipt-%d", id))
	}
	return names
}
