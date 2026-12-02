// Strings and runes: a string is bytes, and a character can be several.
//
// Go stores a string as UTF-8 bytes. An English letter is one byte. A
// Bangla letter is three. len(s) counts bytes, and a rune is one
// character. A profile page shows the first few characters of a name.
//
// Problem: shortByBytes cuts with name[:maxShown], so it cuts bytes. That
// works for "Asif". For "আসিফ" it cuts a letter in half.
//
// Fix: shortByRunes turns the string into []rune first, then cuts. main
// runs both, so you can compare.
//
// Note: a letter like "সি" is two runes. Cutting by runes can split it.
//
// Real use:
//   - a "max 20 characters" check: use utf8.RuneCountInString, not len.
//
// Run: go run ./01-fundamentals/02-data-types/02-strings-runes
package main

import (
	"fmt"
	"unicode/utf8"
)

// maxShown is how many characters of a name the page shows.
const maxShown = 2

func main() {
	english := "Asif"
	name := "আসিফ"
	fmt.Printf("%s: %d bytes, %d runes\n", english, len(english), utf8.RuneCountInString(english))
	fmt.Printf("%s: %d bytes, %d runes\n", name, len(name), utf8.RuneCountInString(name))

	fmt.Println("first byte of", name+":", name[0])
	// name[0] = 'A' // compile error: a string can't be changed. Build a new one
	for i, r := range name {
		fmt.Printf("rune %c (%U) starts at byte %d\n", r, r, i)
	}

	fmt.Println("problem, cut by bytes:")
	show(english, shortByBytes(english))
	show(name, shortByBytes(name))

	fmt.Println("fix, cut by runes:")
	show(english, shortByRunes(english))
	show(name, shortByRunes(name))
}

// show prints a name next to its short form, and whether the short form
// is still valid text.
func show(name, short string) {
	fmt.Printf("  %s -> %q, valid UTF-8: %t\n", name, short+"...", utf8.ValidString(short))
}

// shortByBytes keeps the first maxShown bytes. It can split a letter.
func shortByBytes(name string) string {
	return name[:maxShown]
}

// shortByRunes keeps the first maxShown runes, so no rune is broken.
func shortByRunes(name string) string {
	return string([]rune(name)[:maxShown])
}
