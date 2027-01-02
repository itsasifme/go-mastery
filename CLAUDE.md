# CLAUDE.md

Rules for working on this repo. The goal: learn Go from basic to advanced, with code that looks like real production Go.

## Repo layout

- One Go module (`github.com/itsasifme/go-mastery`) at the root. The Go version is set in `go.mod`. No third-party packages unless there's no other way.
- Three parts: `01-fundamentals/`, `02-concurrency/`, `03-standard-library/`.
- Every folder starts with a 2-digit number in learning order. Numbers start at `01` in every folder and have no gaps. Planned topics already have a folder. A new topic can still be added in the middle: then renumber the folders after it and fix every link.
- Each example is its own folder with one `main.go`, run with `go run ./<path>`.
- `_playground/` is private and gitignored. Never touch it.

## Writing style

- Plain, easy English everywhere: comments, READMEs, commit messages. Short sentences, common words. It should sound like a person wrote it.
- Write for a learner whose first language isn't English. Read it as if you're explaining it to a friend at your desk.
  - One idea per sentence. Most sentences under 20 words. Split a sentence that has "which", "while", "whereas" or several commas.
  - Everyday words: "use" not "utilize", "show" not "demonstrate", "start" not "initiate", "stop" not "terminate", "get" not "obtain", "make sure" not "ensure", "enough" not "sufficient", "about" not "regarding", "to" not "in order to", "so" not "thus" or "hence".
  - Talk to the reader with "you". Contractions like "don't" and "it's" are fine.
  - Use a Go term only after it's been taught, or say what it means in a few words the first time.
  - No semicolons in sentences, no "i.e.", "e.g.", "etc." (write "like" or "for example"), and no em dashes (—). Use a period and start a new sentence.
  - Keep parentheses short. If the part in brackets is a full idea, make it its own sentence.
- Don't write versions that change over time: the repo's Go version, or a package version like `golang.org/x/sync v0.16.0`. They go stale after the next upgrade. Say "see `go.mod`" instead. The Go version that **added** a feature is fine (the `Go` column, "Go 1.25+"), because that never changes.
- Don't use words like "leverage", "robust", "deliberately", "seamlessly", "crucial", "delve", "mechanism", "semantics", "facilitate", "aforementioned", or phrases like "it's important to note", "it's worth noting", "this ensures". They sound like a machine wrote them.

## Go code

- Run `gofmt` (or `goimports`). `go vet ./...` and `go build ./...` must pass.
- Line length: wrap the header and doc comments at 80 characters. Keep every other line under 100 (Uber's soft limit, counting a tab as 4). When an inline comment makes a line too long, move it to its own line above. Break a long call or signature after a comma. The `Run:` and `Race check:` lines can be longer, because a command can't be split. So can a commented-out `// fix:` line when the code alone is that long, because the marker must stay on that line. Keep its comment short, like `// fix: SIGTERM too`.
- Keep the same order in every `main.go`, top to bottom:
  1. header comment, `package main`, imports
  2. package-level `type` (with its methods right after it), `const`, `var`
  3. `func main`
  4. the other functions, in the order `main` uses them

  Never put a function or a `const` block above or below `main` out of this order. Every function has a doc comment.
- Goroutines are **named functions** that take their channels as parameters, with a direction where it fits:

  ```go
  go produce(ch)                     // good
  func produce(out chan<- int) {...}

  go func() { ch <- 1 }()            // avoid: hides how the channel is passed
  ```

  Anonymous functions are only allowed in these four cases:
  - the closure is the lesson (like the loop variable example)
  - `defer func() { recover() }()`
  - `defer func() { done <- struct{}{} }()` when several goroutines share one `done`
  - an API that only takes a func, like errgroup's `g.Go`, singleflight's `g.Do` or `wg.Go`. Keep it to one line that calls a named function: `g.Go(func() error { return fetch(ctx, url) })`. All the work stays in the named function. The one exception is `Range` (`sync.Map`, `iter`): one statement, then `return true` to keep going.

- A function name says exactly what it does. `printBoth` prints two channels. `merge` would sound like fan-in, which returns a channel. Other good names: `readUntilDone`, `stopAfter`, `handleUrgentFirst`.
- Examples under `02-concurrency/` run their work in a goroutine, even when the lesson could be shown in `main` alone. That's what the topic is about.
- **Use the best tool taught so far.** Once a topic is taught, later examples use it the way production code would:
  - after `context/`: stop goroutines with `ctx` (`context.WithCancel`), not a `stop` channel. Use `WithCancelCause` only when the example shows why it stopped.
  - after `waitgroup/`: wait for several goroutines with `sync.WaitGroup`, not one `done` send per goroutine. Waiting for **one** goroutine with `defer close(done)` is still fine. It's standard Go, and main can `select` on it.

  Keep the older way only when it's the lesson, when the example compares the two (say so in the header), or when it really fits better (like `atomic.Bool` for a flag that flips both ways, or a mutex when several fields change together). Never use a topic before its own folder.
- A goroutine that gets stopped (by `stop`, `ctx`, a timeout) must be **doing work until then**, like real code. Don't let it just sit on `<-ctx.Done()`. Loop over small steps and watch for the stop signal in the same `select`, and show how far it got when it stops:

  ```go
  for {
  	select {
  	case <-time.After(50 * time.Millisecond): // simulate one step of work
  		steps++
  	case <-ctx.Done():
  		fmt.Println("stopped after", steps, "steps:", ctx.Err())
  		return
  	}
  }
  ```

- How to name the goroutine function:
  - **Simple demo work** (sleep, send a number, print a step): call it `worker`.
  - **A specific job the example is about** (a database query, an export, a heartbeat, a fetch): name it for that job, like `query`, `export`, `heartbeat`, `fetch`.
  - Don't call it `send` or `run`. Those say nothing about the job.

  ```go
  go worker(ch, done)          // good: simple demo work, main does the receiving
  go query(ctx, done)          // good: the example is about a slow database call
  go send(ch, done)            // avoid
  go run(ctx, "big", d, done)  // avoid
  ```

  Keep send/receive names only when both sides are in the same file (`sendData` and `readData` in 01-bidirectional), or when the direction itself is the lesson (the directional channel examples).

- Loop over a number with `range`, not a C-style loop:

  ```go
  for i := range 3 { ... }        // not: for i := 0; i < 3; i++
  for range workerCount { <-done }
  ```

  Values start at 0. If you need 1 to n, write `i + 1`, and make the comments match.

- **No magic numbers, anywhere.** Every count, buffer size, duration, loop limit and rounding step gets a named constant (`const workerCount = 3`, `stepTime = 100 * time.Millisecond`, `bufferSize = 2`), or comes from the code (`cap(ch)`, `bufferSize + 1`). This includes `time.Sleep`, `time.After`, `WithTimeout`, `Round` and `make(chan T, n)`. Better still, don't count at all when you can stop on a signal, like reading until `ok` is false.
  - Add a short comment when the name alone doesn't say why, like `// longer than timeout, so the timeout wins` or "main and pong must use the same number, or one of them waits forever".
  - Not magic: sample data (values sent on a channel like `ch <- 5`, IDs like `"req-42"`, struct field values in fundamentals), counters starting at `0` or `1`, and a buffer of `1` for "room for one result" when the header says why.
- Use `time.Duration` for any amount of time, and always write the unit (`200 * time.Millisecond`).

### Signal channels

- Signal channels are `chan struct{}` and use the same names everywhere:
  - `stop`: main tells a goroutine to stop. Close it to reach everyone. Only in topics before `context/`. After that, use `ctx` (see "Use the best tool taught so far").
  - `done`: a goroutine tells main it finished.
- Label each one with its direction where it's made:

  ```go
  stop := make(chan struct{}) // main -> workers: "please stop"
  done := make(chan struct{}) // workers -> main: "I'm finished"
  ```

- Report `done` in a `defer` on the first line of the goroutine, so it always runs:
  - one goroutine reports: `defer close(done)`
  - several share `done`: `defer func() { done <- struct{}{} }() // send, not close: others share done`
- main waits for every goroutine it starts (`<-done`, one per goroutine). Then a stuck goroutine shows up as a deadlock, instead of a silent leak. Say so in a comment, like `<-done // proves fetch stopped too`.

## Comments

- Don't start comments with `!`, `?` or `*` to get colors. They aren't Go style, and they show up in `go doc` and on GitHub. `.vscode/settings.json` already colors the title on line 1 and the repo's own markers with the Highlight extension: `Problem:`/`// problem`, `Fix:`/`// fix:`, `Try:`, `Note:`, `Real use:`, `Run:` and `Race check:`. Case doesn't matter.

- A comment doesn't repeat a number that can change. Put the number in the code once and describe it in words:

  ```go
  // ❌ The other 2 workers wait forever.    // 3 = main + 2 stuck
  // ✅ The other workers wait forever.      // main + (workerCount - 1) stuck
  ```

  The exception is when the numbers are the lesson and won't change, like a timeline of the output ("0ms sent 1 ... 200ms got 1").

- Check every comment against the real output. If the code changes (like `range 3` starting at 0), update the comments too.

## Header comment

Every `main.go` starts with this comment. `Real use` and `Run` are always there. Leave out other parts that don't apply.

```go
// <Title>: <what it shows in one line>.
//
// <A few short lines on what happens and why.>
//
// Problem: <what goes wrong>.          (problem examples only)
//
// Fix: <how to fix it>. Uncomment the "fix:" line.
//
// Try: <a small change to see something new>.
//
// Note: <a related tip or link to another example>.
//
// Real use:
//   - <where this shows up in real programs>
//
// Run: go run ./<path>
// Race check: go run -race ./<path>   (race examples only, see below)
package main
```

- Add a `Race check:` line right after `Run:` in every example about avoiding races (`mutex`, `rwmutex`, `atomic`), and in any other example where `go run -race` reports a race (like goroutines/03-loop-variable). Problem examples that show a race should say in the header that `-race` reports it. Fixed and safe examples should run clean.

- An example needs `Problem:` and `Fix:` when it exists to solve a problem: most concurrency tools, and basics that prevent a bug (like shadowing or int division). A plain "how it works" example, like declaring a struct, doesn't need one.
- Problem examples show the problem and the fix. Pick the way that fits:
  - **Both run:** when the problem doesn't stop the program, put the problem and the fix in two functions with clear names (like `averageIntDivide` and `averageFloatDivide`), and run both in `main`. One run shows the wrong result next to the right one. The header says "main runs both, so you can compare."
  - **Comment toggle:** when the problem stops the program (deadlock, panic, a hang) or can't run next to the fix, ship **showing the problem**. The fix stays commented out with a `// fix:` marker on the line. If lines must be removed, mark them `// problem`.
- Only one `Note:` per header. One short note goes right after `Note:`. When there's more to say, put each point under it as a sub point, the same way as `Real use:`:

  ```go
  // Note:
  //   - compare with 01-basic, where every step had one goroutine.
  //   - this only works inside one server. Across servers, use a database
  //     lock.
  ```

- **Real use** gives concrete production cases that name real APIs: `r.Context()`, `db.QueryContext`, `signal.NotifyContext`, `json.Unmarshal(data, &user)`. Don't write vague bullets like "useful in servers".
- When an example uses a tool that only works inside one program (mutex, atomic, Once, singleflight, semaphore, a cache in memory) for something that real apps run on many servers, add a `Note:` that says so. Decide with "what breaks if each server does this on its own?". If the result would be **wrong** (shared stock, a limit for the whole app, "only once ever"), name the shared fix: the database, Redis or a queue. If it's only **extra work** or copies that differ for a short time, say it's usually fine. Start with "This only works inside one server." or similar, like mutex/05-try-lock. The rule is explained in 02-concurrency/README.md ("One server or many?").
- When an example builds on an earlier one, say what's different. For example: "Compare with select/04-timeout: there, main stopped waiting, but the work kept running." A small side-by-side table is fine too.
- Links to other examples:
  - another topic: the topic name without its number, then the example folder with its number, like `(see channels/02-closing/02-broadcast)` or `(see waitgroup/01-basic)`. Never `(see 05-waitgroup)` or `(see 02-closing)`.
  - the same topic: just the folder, like `(see 05-leak)`.
  - always point to a specific example, not a whole topic.

## Topic README

Each topic README has these sections, in this order:

1. Title and one or two lines on what it is. A sub-topic README adds a link to its parent's table under it: `See the [full API overview](../README.md#api).`, or `See the [full syntax overview](../README.md#syntax).` when the parent's section is `## Syntax`.
2. `## Why`: **Problem:** and **Solution:**, each in its own paragraph (with a blank line between them).
   - When something flows or waits (channels, select, context, mutex, patterns), end the section with one Mermaid diagram: `flowchart TB` with two subgraphs, `Problem["Problem: ..."]` first and then `Fix["Fix: ..."]`. Each subgraph starts with `direction LR`, and the last line is `Problem ~~~ Fix` so Problem always shows above Fix. Draw that section's own Problem and Solution, nothing new. Skip it for API and syntax topics where nothing moves (strings, atomic, pool, fundamentals).
   - At most one diagram per README, about 8 nodes or fewer. Use the names from the code (`hub`, `merge`, `ctx`). Solid arrows are what happens, and dotted arrows are what goes wrong or never arrives. Put labels in quotes: `-->|"ch <- v"|`.
   - The text must make sense without the diagram. Mermaid doesn't render in a terminal or in VS Code's built-in preview.
3. `## Import`: only for topics whose API comes from a package (like `sync`, `context`, `encoding/json`, `golang.org/x/sync/semaphore`). Skip it for syntax topics (goroutines, channels, select, patterns, most fundamentals). It has:
   - a Go code block with the `import` line, like `import "sync/atomic"`, or an `import (...)` block when the topic uses several packages.
   - one line on where it comes from: "Standard library, so there is nothing to download." Or, for anything else: "Not in the standard library. It comes from the `golang.org/x/sync` module. `go.mod` says which version this repo uses."
   - one bullet per import path with the package name and how you call it. When the name isn't the whole path, say it's the last part: "`encoding/json`: the package name is `json`, the last part of the path, so you write `json.Marshal`."
   - Terms: the **import path** is what goes in `import "..."`. The **package name** is what you type in code. The **module** is what `go.mod` lists (`golang.org/x/sync`).
   - A planned topic with no `## Why` yet puts `## Import` right before its first section.
4. The main table, with a link to the example that shows each row (`none` if no example shows it). Name the section by what its rows are:

   | Section | Rows are | Topics |
   | --- | --- | --- |
   | `## API` | functions and types from a package | `sync`, `context`, errgroup, `encoding/json` |
   | `## Syntax` | parts of the language itself: keywords, operators, built-ins | fundamentals, goroutines, channels, select |
   | `## Idioms` | known ways to put syntax together, not a library | patterns |

   - Every row says what kind of thing it is. Either add a `Kind` column, or, when there are several of each kind, use one table per kind (like context/README.md: Type, Method, Variable, Function).
   - Syntax tables (fundamentals, channels, select) have four columns: Syntax, Kind, What it does, Example. Kinds: `keyword` (`go`, `default:`), `statement` (`select`, `for range`), `operator` (`&x`, `ch <- v`, `v.(T)`), `built-in` (`make`, `close`, `len`, `new`), `type` (`*T`, `chan<- T`, `any`), `declaration` (`type T struct`, `func (r T) M()`), `literal` (`T{a, b}`), `field`, `tag`, `value` (`nil`), `function`, `method`, and `rule` for a behaviour rather than code you write ("several cases ready", "`ch <- v` when full"). Join two with `+` when a row mixes them.
   - When a topic has both a built-in way (no import) and a package way, use one table for each, with a short heading like "Built in: a buffered channel" and "`golang.org/x/sync/semaphore`".
   - Idiom tables (patterns/) name the first column `Idiom` instead of adding a Kind column. Every row is an idiom.
   - Package function tables add `Kind`, `Returns` and `Go` (the version it was added in). `Kind` goes right after the API column and says what each row is: `type` (including `var x T`), `function` (called on the package, like `sync.OnceFunc`), `method` (called on a value, like `once.Do`), or `variable` (like `context.DeadlineExceeded`). Use `built-in` or `syntax` for rows like `make(chan T, n)`. Show newer APIs too, even ones this repo can't use yet: `x.NewThing() | 1.27 | ... | none (newer than this repo's Go version)`.
5. `## Examples`: a table with Example, Run, and What it shows.
   - When the example's header has `Problem:` and `Fix:`, write the row the same way: "Problem: <what goes wrong>. Fix: <how it's fixed>". Keep both short.
   - A syntax or basics example with no problem just says what it shows. Don't invent a problem for it.
6. `## X or Y?`, only when the topic has a tool people mix it up with, like "`once.Do` or `OnceFunc`?", "singleflight or `Once`?" and "Atomic or `Mutex`?". One short line on what they share, a comparison table, and a line on which to pick. Optional.
7. `## Things to remember`: short bullets. Bold only the key part of the most important bullets, not every bullet. If everything is bold, nothing stands out.
   - When an example shows the point, end the bullet with that example's folder number in backticks and brackets: (`01`), or (`02`, `03`) for more than one. The reader opens that folder to see it run. A general fact that no example shows, like "A zero `sync.Mutex` is ready to use", needs no ref.
   - For a tool that only works inside one server (mutex, rwmutex, atomic, Once, semaphore, singleflight), add one bullet that says when that's fine and when to use the database or Redis. End it with `See [One server or many?](../README.md#one-server-or-many).` Fix the `../` so the link reaches 02-concurrency/README.md.
8. `## Go version notes` if something changed in a Go version.

When a topic gets code:

- remove the `> 📝 Planned` line
- replace "Examples to add" with the real Examples table
- change its row in the root `README.md` from 📝 to ✅

## Before you say it's done

- `gofmt -l .` prints nothing, and `go vet ./...` and `go build ./...` pass.
- Run every example you touched. Problem examples should fail the way the header says (panic, deadlock, leak).
- For examples with a `Race check:` line, run that command too. Only examples that show a race on purpose may report one.
- Try the `fix:` and `Try:` lines on a copy and check they do what the comment says.
- Check that the README links work.

## Git

- Commits are authored only by the repo owner. **Never add a `Co-Authored-By` line or any Claude attribution.**
- One commit per file or change.
- Don't push. The owner pushes.
- Format: `<emoji> <Type>: <description>`. Use an imperative, lowercase verb after the colon, no period at the end, and 72 characters at most. Prefer the subject only.
- Types: 🎉 Init, ✏️ Add, ✨ Feature, 🆙 Update, 🐛 Fix, 🔨 Refactor, 🔥 Remove, 📝 Docs, 💡 Comment, 🎨 Style, ⚡ Perf, 🧪 Test, 🔒 Security, 📦 Build, 🚀 CI, 🧹 Chore, ⏪ Revert.
- Pick the type by what changed:

  | Type | Use it when | Example |
  | --- | --- | --- |
  | ✏️ Add | a new example or file | a new TryLock example |
  | 🆙 Update | an example now does, prints or teaches something different | run the work in a goroutine, change the scenario |
  | 🐛 Fix | an example was wrong: a bug, a race, or a wrong claim | a cache that could load twice |
  | 🔨 Refactor | the code changes, but the output and the lesson stay the same | rename, magic number to a named const, move a function or folder |
  | 🎨 Style | formatting only, nothing else changes. Rare here | gofmt, whitespace |
  | 📝 Docs | README and other markdown files | a new README row or link |
  | 💡 Comment | only comments change: the header, a doc comment or an inline comment | explain problem and fix in ticker comment |
  | 🔥 Remove | an example or file is deleted | |
- The subject must make sense on its own. Name the topic in words, and say what the change teaches or why.
- **Never use folder numbers** in a commit message. The same numbers repeat in every topic.

  ```text
  ❌ ✏️ Add: write drain after close example
  ❌ 🔨 Refactor: move range example to 02-closing
  ✅ ✏️ Add: buffered channel example showing values survive close
  ✅ ✏️ Add: select example making urgent jobs go before normal ones
  ```
