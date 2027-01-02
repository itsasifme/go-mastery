# Structs

A struct groups related fields into one type.

## Why

**Problem:** related values, like a user's name, email and address, kept as separate variables are easy to mix up and painful to pass around.

**Solution:** a struct groups them into one named type, with a name for each field.

## Syntax

| Syntax | Kind | What it does | Example |
| --- | --- | --- | --- |
| `type T struct { ... }` | declaration | Define a struct | [01-basic-fields](01-basic-fields/) |
| `T{a, b}` | literal | Create a value, fields in order. Adding a field later breaks it | none (see the note in [01-basic-fields](01-basic-fields/)) |
| `T{Name: a}` | literal | Create a value, fields by name | [01-basic-fields](01-basic-fields/), [02-function-field](02-function-field/) |
| `s.field` | operator | Read or change a field | [01-basic-fields](01-basic-fields/) |
| a `func` field | field | Store behaviour in a field | [02-function-field](02-function-field/) |
| `` `json:"name"` `` | tag | A field tag, read by packages like `encoding/json` | [03-json-tags](03-json-tags/) |
| embedded struct | field | Its fields are promoted to the outer struct | [03-json-tags](03-json-tags/) |

## Examples

| Example | Run | What it shows |
| --- | --- | --- |
| `01-basic-fields` | `go run ./01-fundamentals/07-structs/01-basic-fields` | Read and change struct fields |
| `02-function-field` | `go run ./01-fundamentals/07-structs/02-function-field` | A struct field that holds a function |
| `03-json-tags` | `go run ./01-fundamentals/07-structs/03-json-tags` | Problem: without tags, JSON keys are the Go field names, like `Name`. Fix: tags like `json:"name"` |

## Things to remember

- **Only fields that start with a capital letter go into JSON.**
- In `03-json-tags`, `Address` is embedded in `User`, so its fields show up at the top level of the JSON.
