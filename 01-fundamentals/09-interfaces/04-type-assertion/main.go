// Type assertion: get the real value back out of an interface.
//
// x.(T) means "x really holds a T, give it to me as a T". If you're wrong,
// the program panics. The two-value form, v, ok := x.(T), never panics.
// The settings map[string]any has the retry count as the text "3".
//
// Problem: retriesOrPanic uses settings["retries"].(int). The value is a
// string, so the program panics with "interface conversion".
//
// Fix: retriesOrDefault uses the two-value form and falls back to a
// default. Use the "fix:" line instead of the line above it.
//
// Note: T can also be an interface, like w.(io.Closer).
//
// Real use:
//   - if f, ok := w.(http.Flusher); ok { f.Flush() } to stream data.
//
// Run: go run ./01-fundamentals/09-interfaces/04-type-assertion
package main

import "fmt"

// defaultRetries is used when the retries setting isn't an int.
const defaultRetries = 3

func main() {
	// Values of different types. "retries" was written as text by mistake.
	settings := map[string]any{
		"appName": "shop",
		"debug":   true,
		"retries": "3",
	}

	name := settings["appName"].(string) // it is a string, so this works
	fmt.Println("app:", name)

	debug, ok := settings["debug"].(bool)
	fmt.Println("debug:", debug, "ok:", ok)

	port, ok := settings["port"].(int) // missing key: nil, so ok is false
	fmt.Println("port:", port, "ok:", ok)

	retries := retriesOrPanic(settings) // problem: panics, because "retries" is a string
	// retries := retriesOrDefault(settings) // fix: checks the type and falls back to a default
	fmt.Println("retries:", retries)
}

// retriesOrPanic assumes "retries" holds an int. It panics if it doesn't.
func retriesOrPanic(settings map[string]any) int {
	return settings["retries"].(int)
}

// retriesOrDefault checks the type first, and returns defaultRetries when
// "retries" isn't an int.
func retriesOrDefault(settings map[string]any) int {
	retries, ok := settings["retries"].(int)
	if !ok {
		fmt.Printf("retries is a %T, not an int. Using %d\n", settings["retries"], defaultRetries)
		return defaultRetries
	}
	return retries
}
