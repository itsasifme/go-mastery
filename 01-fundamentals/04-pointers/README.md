# Pointers

A pointer holds the memory address of a value. You can use it to read or change that value.

## Why

**Problem:** Go passes everything by value. A function gets a copy, so it can't change the caller's variable. A big struct is also copied on every call.

**Solution:** pass a pointer, which is the address of the value. The function can change the original, and only the address (8 bytes) is copied.

## Syntax

| Syntax | Kind | What it does | Example |
| --- | --- | --- | --- |
| `&x` | operator | The address of `x` | [01-basic](01-basic/) |
| `*T` | type | The type "pointer to a `T`" | [01-basic](01-basic/) |
| `*p` | operator | Read or change the value `p` points to | [01-basic](01-basic/) |
| `new(T)` | built-in | Make a zero `T` and return a `*T` | none |
| `nil` | value | A pointer to nothing. `*p` on it panics | none |

## Examples

| Example | Run | What it shows |
| --- | --- | --- |
| `01-basic` | `go run ./01-fundamentals/04-pointers/01-basic` | Change an int and a struct through a pointer, and print the addresses |

## Things to remember

- The printed addresses are different on every run.
- **Changing `*p` changes the original variable**, because `p` points at it (`01`).
- `p.field` works on a struct pointer. Go reads it as `(*p).field` (`01`).
