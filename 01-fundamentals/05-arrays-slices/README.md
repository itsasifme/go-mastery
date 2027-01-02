# Arrays and Slices

Arrays have a fixed size. Slices are flexible and are what you use most of the time.

## Why

**Problem:** most data is a list: cart items, orders, rows from a database. You often don't know how long the list will be. A fixed-size list can't grow, and copying a big list on every call is slow.

**Solution:** an array is a fixed-size list, and Go copies it like any other value. A slice is a small view on an array. It can grow with `append`, and passing it around doesn't copy the items. The catch is that two slices can share the same array, so a change in one can show up in the other.

## Syntax

| Syntax | Kind | What it does | Example |
| --- | --- | --- | --- |
| `[n]T` | type | An array of `n` items. The size is part of the type | [01-arrays](01-arrays/) |
| `[n]T{a, b}` | literal | An array with its first items set. The rest start at zero | [01-arrays](01-arrays/) |
| `a == b` on arrays | operator | Compare two arrays of the same type, item by item | [01-arrays](01-arrays/) |
| `b := a` on arrays | rule | Copies every item. Passing an array to a function copies it too | [01-arrays](01-arrays/) |
| `[]T` | type | A slice: a view on an array that can grow | [02-slice-basics](02-slice-basics/) |
| `var s []T` | value | A nil slice. Length 0, and ready for `append` and `range` | [02-slice-basics](02-slice-basics/) |
| `len(s)`, `cap(s)` | built-in | How many items it has, and how many fit before it needs a bigger array | [02-slice-basics](02-slice-basics/) |
| `s = append(s, v)` | built-in | Add items. Returns the new slice, which may use a new array | [02-slice-basics](02-slice-basics/) |
| `make([]T, len, cap)` | built-in | A slice with a set length and room for more | [02-slice-basics](02-slice-basics/) |
| `s[low:high]` | operator | A slice of items from `low` up to, not including, `high`. Shares the array | [03-shared-memory](03-shared-memory/) |
| `s[low:high:max]` | operator | Same, but also sets `cap`, so `append` can't write past `high` | [03-shared-memory](03-shared-memory/) |
| `copy(dst, src)` | built-in | Copy items into another slice. Returns how many it copied | [03-shared-memory](03-shared-memory/) |

## `slices` package

`slices` is in the standard library, so there is nothing to download. Write `import "slices"`.

| API | Kind | Returns | Go | What it does | Example |
| --- | --- | --- | --- | --- | --- |
| `slices.Contains(s, v)` | function | `bool` | 1.21 | Is `v` in the slice? | [04-slices-package](04-slices-package/) |
| `slices.Index(s, v)` | function | `int` | 1.21 | Where `v` is, or `-1` | [04-slices-package](04-slices-package/) |
| `slices.Sort(s)` | function | nothing | 1.21 | Sort the slice in place | [04-slices-package](04-slices-package/) |
| `slices.BinarySearch(s, v)` | function | `int, bool` | 1.21 | Find `v` fast in a sorted slice | [04-slices-package](04-slices-package/) |
| `slices.Min(s)`, `slices.Max(s)` | function | `T` | 1.21 | Smallest and biggest item. Panics on an empty slice | [04-slices-package](04-slices-package/) |
| `slices.Clone(s)` | function | `[]T` | 1.21 | A copy that shares nothing | [04-slices-package](04-slices-package/) |
| `slices.SortFunc(s, cmp)` | function | nothing | 1.21 | Sort with your own compare function, like by a struct field | none |
| `slices.Equal(a, b)` | function | `bool` | 1.21 | Same length and same items? | none |

## Examples

| Example | Run | What it shows |
| --- | --- | --- |
| `01-arrays` | `go run ./01-fundamentals/05-arrays-slices/01-arrays` | Problem: a function that gets an array changes its own copy. Fix: pass a pointer |
| `02-slice-basics` | `go run ./01-fundamentals/05-arrays-slices/02-slice-basics` | A cart that grows with `append`, with `len` and `cap` printed on every add, and `make` with a known size |
| `03-shared-memory` | `go run ./01-fundamentals/05-arrays-slices/03-shared-memory` | Problem: appending to a page of orders overwrites the next order. Fix: copy the page first |
| `04-slices-package` | `go run ./01-fundamentals/05-arrays-slices/04-slices-package` | Search, sort and copy a price list with the `slices` package |

## Things to remember

- **Always use the result of `append`.** It may create a new array behind the scenes (`02`).
- A nil slice works with `append`, `len` and `range`. **You don't need to `make` it first** (`02`).
- When you know the size, use `make([]T, 0, n)` so `append` doesn't keep making new arrays (`02`).
- Slicing a slice doesn't copy it. **Both slices share the same data** (`03`).
- **`append` on a slice of a slice can overwrite the original.** Copy it first, or set `cap` with `s[low:high:max]` (`03`).
- `slices.BinarySearch` only works on a **sorted** slice (`04`).
- A nil slice and an empty slice both have length 0, but JSON shows them as `null` and `[]`.

## Go version notes

- The `slices` package came in Go 1.21.
- `for i := range 10` needs Go 1.22.
