# Go Slices, Strings, and Goroutines: Reading List

This reading list is for learning how Go handles memory, text, and concurrency—not just memorizing syntax. It combines official documentation, practical references, and community discussions.

## 1. Slices: internals, memory, and `append`

A slice is a descriptor of part of an underlying array. Understanding its length, capacity, and relationship to that array helps explain sharing, copying, and allocation behavior.

### Recommended resources

1. [A Tour of Go: Slices](https://go.dev/tour/moretypes/7) — interactive introduction to slices, `make`, `append`, length, and capacity.
2. [Effective Go: Slices](https://go.dev/doc/effective_go#slices) — how slices behave when passed to functions and how they can share an underlying array.
3. [Go Slices: usage and internals](https://go.dev/blog/slices-intro) — a detailed explanation of slice representation, growth, copying, and memory retention.
4. [Arrays, slices (and strings): The mechanics of `append`](https://go.dev/blog/slices) — explores slice headers, capacity, and what happens when appending.
5. [Gopher Reading List](https://github.com/enocom/gopher-reading-list) — a curated collection that includes “Slices from the ground up” and the mechanics of `append`.
6. [Slices from the ground up](https://dave.cheney.net/2018/07/12/slices-from-the-ground-up) — another explanation of slice behavior and implementation.
7. [Robust generic functions on slices](https://go.dev/blog/generic-slice-functions) — modern guidance on slice utilities and memory retention.

### Things to understand

- How slices relate to arrays.
- The slice descriptor: pointer, length, and capacity.
- Slice literals versus `make`.
- How `append` works and when it may allocate a new underlying array.
- How two slices can share an underlying array.
- How a small slice can keep a large backing array in memory.
- When and how to copy a slice.

## 2. Strings: bytes, runes, and Unicode

Go strings are immutable sequences of bytes. They often contain UTF-8 text, but a string is not itself a sequence of Unicode characters.

### Recommended resources

1. [Strings, bytes, runes and characters in Go](https://go.dev/blog/strings) — the essential explanation of strings, UTF-8, bytes, and runes.
2. [Go language specification: String types](https://go.dev/ref/spec#String_types) — the formal definition of Go strings.
3. [Package `strings`](https://pkg.go.dev/strings) — standard-library operations for working with strings.

### Things to understand

- The difference between a byte and a rune.
- UTF-8 encoding and why `len("你好")` counts bytes, not characters.
- Why indexing a string returns a byte.
- How `range` over a string iterates over Unicode code points (runes).
- Converting between `string` and `[]byte`.
- Using `strings.Builder` for efficient string construction.
- String immutability.

Try this example:

```go
s := "Hello, 世界"

fmt.Println(len(s))

for i, r := range s {
    fmt.Printf("%d: %c\n", i, r)
}
```

## 3. Goroutines: concurrency and synchronization

Learning goroutines means going beyond `go myFunction()`: study communication, synchronization, cancellation, scheduling, and the bugs that can arise when concurrent code shares data.

### Recommended resources

1. [Go Wiki: LearnConcurrency](https://go.dev/wiki/LearnConcurrency) — a curated learning path from introductory concepts to more advanced concurrency.
2. [Go Concurrency Patterns: Pipelines and cancellation](https://go.dev/blog/pipelines) — practical pipeline examples and cancellation techniques.
3. [Share Memory By Communicating](https://go.dev/blog/share-memory-by-communicating) — explains Go's approach to communication and shared data.
4. [Go Concurrency Patterns — Rob Pike](https://go.dev/talks/2012/concurrency.slide) — slides and a link to the classic talk.
5. [Introducing the Go Race Detector](https://go.dev/blog/race-detector) — why and how to check programs for data races.
6. [Go memory model](https://go.dev/ref/mem) — the guarantees that define how concurrent operations interact.
7. [Package `context`](https://pkg.go.dev/context) — APIs for deadlines, cancellation, and request-scoped values.

### Things to understand

- Goroutines versus operating-system threads.
- The Go scheduler and the G-M-P model.
- Buffered and unbuffered channels.
- `sync.WaitGroup`, `sync.Mutex`, and `sync.RWMutex`.
- `select` statements.
- Deadlocks, goroutine leaks, and data races.
- Context-based cancellation.
- Worker pools and pipelines.
- When channels are useful and when a mutex is simpler.

## 4. Reddit discussions and community perspectives

Community discussions can add practical examples, common mistakes, and alternative viewpoints. Treat them as discussion and experience—not as a substitute for the language documentation.

### Specific discussions

1. [How do you practice concurrency features of Golang?](https://www.reddit.com/r/golang/comments/1uzys5f/how_do_you_practice_concurrency_features_of_golang/) — ideas for practicing goroutines and synchronization. One recommendation in the discussion is *Concurrency in Go* by Katherine Cox-Buday.
2. [I created a video explaining Go concurrency from the ground up](https://www.reddit.com/r/golang/search/?q=I%20created%20a%20video%20explaining%20Go%20concurrency%20from%20the%20ground%20up&restrict_sr=1) — look for the discussion and its linked video; the progression covers goroutines, wait groups, channels, `select`, contexts, and mutexes.
3. [Demystifying Golang Channels, Goroutines, and Optimal Concurrency](https://www.reddit.com/r/golang/comments/1303cjb/demystifying_golang_channels_goroutines_and/) — discussion of channel and worker patterns, concurrency choices, and trade-offs.
4. [Go concurrency and channel internals discussions](https://www.reddit.com/r/golang/search/?q=Go%20concurrency%20channel%20internals&restrict_sr=1) — Reddit search for deeper discussions of the scheduler, channels, and runtime internals.
5. [When to use a mutex instead of channels](https://www.reddit.com/r/golang/search/?q=when%20to%20use%20a%20mutex%20instead%20of%20channels&restrict_sr=1) — Reddit search for discussions comparing mutexes and channels.

### More Reddit searches

- [Go slice internals](https://www.reddit.com/r/golang/search/?q=Go%20slices%20internals&restrict_sr=1)
- [Strings, runes, and UTF-8](https://www.reddit.com/r/golang/search/?q=Go%20strings%20runes%20UTF-8&restrict_sr=1)
- [Goroutines and channels](https://www.reddit.com/r/golang/search/?q=Go%20goroutines%20channels&restrict_sr=1)
- [Go scheduler and G-M-P](https://www.reddit.com/r/golang/search/?q=Go%20scheduler%20GMP&restrict_sr=1)
- [Slice memory allocation](https://www.reddit.com/r/golang/search/?q=Go%20slice%20memory%20allocation&restrict_sr=1)

## 5. Suggested learning order

| Order | Topic | Goal |
| --- | --- | --- |
| 1 | Arrays and slices | Understand how slices refer to arrays |
| 2 | Slice internals | Understand length, capacity, sharing, and reallocation |
| 3 | Strings and bytes | Understand UTF-8 and byte-based string operations |
| 4 | Runes | Understand iteration over Unicode code points |
| 5 | Goroutines | Understand concurrent execution |
| 6 | Wait groups and mutexes | Learn to synchronize goroutines |
| 7 | Channels | Learn to communicate between goroutines |
| 8 | `select` and context | Handle multiple communications and cancellation |
| 9 | Scheduler internals | Explore the G-M-P model |
| 10 | Race detector | Find data races in concurrent programs |
