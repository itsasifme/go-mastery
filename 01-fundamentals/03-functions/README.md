# Functions

How to write functions in Go, return more than one value, and pass functions around like any other value.

## Why

**Problem:** a function often has two things to say: a result, and whether it worked. Many languages use exceptions for the second part, and a missed exception crashes the program far from where it happened. Code also often needs to be told *what to do*, like which discount rule to use, not just which values to use.

**Solution:** a Go function can return several values, so a result and an error come back together and the caller checks the error right there. Functions are also values: you can store them in variables, pass them to other functions, and write closures that remember variables around them.

## API

| Syntax | Kind | What it does | Example |
| --- | --- | --- | --- |
| `func f(a, b int) int` | declaration | A function with two int parameters that returns an int | [01-multiple-returns](01-multiple-returns/) |
| `func f() (int, error)` | declaration | Return more than one value | [01-multiple-returns](01-multiple-returns/) |
| `v, err := f()` | statement | Get every returned value | [01-multiple-returns](01-multiple-returns/) |
| `v, _ := f()` | statement | Throw a returned value away | [01-multiple-returns](01-multiple-returns/) |
| `func f(prices ...int)` | declaration | Variadic: zero or more arguments. Inside, `prices` is a slice | [02-variadic](02-variadic/) |
| `f(s...)` | operator | Pass each item of a slice as its own argument | [02-variadic](02-variadic/) |
| `func() { ... }` | literal | A function with no name, written inside another one | [03-closures](03-closures/) |
| closure | rule | A function literal keeps the variables around it alive, and sees their latest value | [03-closures](03-closures/) |
| `func(int) int` | type | The type of a function: what it takes and what it returns | [04-function-values](04-function-values/) |
| `f` without `()` | value | The function itself, to store or pass. With `()` you call it | [04-function-values](04-function-values/) |
| `func f() (n int, err error)` | declaration | Named results: the return values get names and start at their zero value | none |

## Examples

| Example | Run | What it shows |
| --- | --- | --- |
| `01-multiple-returns` | `go run ./01-fundamentals/03-functions/01-multiple-returns` | Problem: throwing the error away with `_` makes "not sold here" look like "0 left". Fix: check `err` first |
| `02-variadic` | `go run ./01-fundamentals/03-functions/02-variadic` | A cart total that takes any number of prices, and a slice passed with `...` |
| `03-closures` | `go run ./01-fundamentals/03-functions/03-closures` | Order and refund IDs from two closures, each with its own count |
| `04-function-values` | `go run ./01-fundamentals/03-functions/04-function-values` | A checkout that takes its discount rule as a function |

## Things to remember

- **Check `err` on the line right after the call.** Use the result only when `err` is nil (`01`).
- **Don't throw an error away with `_`** unless you're sure it can't fail. The other value is then usually a zero value that looks real (`01`).
- The variadic parameter must be the last one. To pass a slice, write `f(s...)` (`02`).
- **A closure keeps the variable itself, not a copy of its value** (`03`).
- Since Go 1.22, every loop round gets its own loop variable. Closures made in a loop no longer share one variable (see [goroutines/03-loop-variable](../../02-concurrency/01-goroutines/03-loop-variable/)).
- Go always passes a copy. But a copy of a slice, map, or pointer **still points to the same data**.
- **A `nil` function value panics when called.** Check it first when it's optional (`04`).
