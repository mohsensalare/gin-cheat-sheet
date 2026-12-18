# Prerequisites: Go for Python developers

English | [فارسی](Prerequisites_fa.md) | [Back to the cheat sheet](Readme.md)

This page collects the things that differ between Go and Python and cause bugs later if you don't know them: memory, data structures and concurrency. Learn the basic syntax from [A Tour of Go](https://go.dev/tour/) first, then read this.

Every example with output has been run. The Go examples live in [prereq/prereq_test.go](prereq/prereq_test.go), and `go test ./prereq` checks their output. "Python" on this page means CPython.

## Table of Contents

1. [Memory](#memory)
   - [A variable is the value](#a-variable-is-the-value)
   - [Pointers](#pointers)
   - [Stack and heap](#stack-and-heap)
   - [Garbage collector](#garbage-collector)
   - [Closing resources with defer](#closing-resources-with-defer)
2. [Data structures](#data-structures)
   - [Numbers](#numbers)
   - [list and slice](#list-and-slice)
   - [dict and map](#dict-and-map)
   - [set and tuple](#set-and-tuple)
   - [Strings](#strings)
   - [Classes, structs and interfaces](#classes-structs-and-interfaces)
3. [Concurrency](#concurrency)
   - [Goroutines, threads and asyncio](#goroutines-threads-and-asyncio)
   - [Waiting for results](#waiting-for-results)
   - [Channels](#channels)
   - [Races and locks](#races-and-locks)
   - [Timeouts and cancellation](#timeouts-and-cancellation)
   - [Errors and panics in goroutines](#errors-and-panics-in-goroutines)
4. [What this means in Gin](#what-this-means-in-gin)
5. [Test yourself](#test-yourself)

## Memory

### A variable is the value

In Python a variable is a name that points to an object. `b = a` makes a second name for the same object.

**Python**

```python
class Book:
    def __init__(self, title):
        self.title = title

a = Book("Go")
b = a  # two names, one object
b.title = "Django"
print(a.title)  # Django
```

In Go a variable holds the value itself. `b := a` makes another complete struct.

**Go**

```go
type Book struct{ Title string }

a := Book{Title: "Go"}
b := a // a full copy
b.Title = "Django"
fmt.Println(a.Title) // Go
```

Passing to a function works the same way: Go always passes a copy. But a copy of some types still points at shared data:

| Type | After `b := a` |
|---|---|
| numbers, `bool`, arrays, structs | independent |
| `string` | independent; strings are immutable |
| slice | separate length, shared elements |
| map, channel, pointer | both refer to the same thing |

Copying a struct is shallow. If a field is a slice or a map, both copies share that field's data.

The same behaviour shows up in loops, where almost everyone gets caught once:

```go
type Book struct{ Price int }
books := []Book{{Price: 10}, {Price: 20}}

for _, b := range books {
	b.Price = 0 // changes the copy
}
fmt.Println(books) // [{10} {20}]

for i := range books {
	books[i].Price = 0 // changes the element
}
fmt.Println(books) // [{0} {0}]
```

### Pointers

When a function should change the original value, you give it the address. `&book` is "the address of `book`", and `*Book` is the type "address of a Book".

**Go**

```go
type Book struct{ Title string }

byValue := func(b Book) { b.Title = "changed" }
byPointer := func(b *Book) { b.Title = "changed" }

book := Book{Title: "Go"}
byValue(book)
fmt.Println(book.Title) // Go
byPointer(&book)
fmt.Println(book.Title) // changed
```

- An empty pointer is `nil`. Reading a field through it panics, like an `AttributeError` on `None`.
- A pointer is also how you say "no value": `*int` can be `nil`, but an `int` is always a number.
- Comparing two pointers with `==` is like `is` in Python. Comparing two structs with `==` compares their fields.
- Ordinary Go has no pointer arithmetic like C.

### Stack and heap

In CPython every object lives on the heap. In Go the compiler decides for each value: if it is still needed after the function ends, it goes to the heap. Otherwise it usually stays on the stack and is freed at no cost when the function returns. This is called escape analysis.

```go
func NewBook() *Book {
	b := Book{Title: "Go"}
	return &b // safe: the compiler moves b to the heap
}
```

Unlike in C, this code is safe. You never call `malloc` or `free`. If you're curious, `go build -gcflags=-m` prints the compiler's decisions.

The memory layout differs too. A Python list is an array of addresses, while a slice keeps the values themselves side by side:

```text
Python list                      Go []int64

[ ptr | ptr | ptr ]              { ptr, len=3, cap=3 }
   |     |     |                    |
   v     v     v                    v
  int   int   int                [ 1 | 2 | 3 ]

8 bytes per pointer              8 bytes per number
+ 28 bytes per int object
```

So a million distinct numbers take about 36 MB in Python and about 8 MB in a `[]int64`. They're also faster for the CPU to read, because the data is contiguous.

```go
type Point struct{ X, Y int64 }

fmt.Println(unsafe.Sizeof(int64(1)))      // 8
fmt.Println(unsafe.Sizeof(Point{}))       // 16
fmt.Println(unsafe.Sizeof([1000]Point{})) // 16000
```

### Garbage collector

Both languages free memory for you, but at different times.

| | CPython | Go |
|---|---|---|
| Method | reference counting, plus a GC for cycles | mark and sweep, running alongside the program |
| When memory is freed | usually the moment the last reference goes away | some time later |
| Tuning | the `gc` module | `GOGC` and `GOMEMLIMIT` |

Two practical consequences:

- Never rely on the GC to close files or connections. That is the next section.
- In a container, set `GOMEMLIMIT` a little below the memory limit, for example `900MiB` for a 1 GB limit. By default there is no limit, and the GC doesn't know about the container's. It is a soft limit: it makes the GC work harder, but it can't stop a memory leak.

### Closing resources with defer

`defer` does the job of `with` and `finally`: it saves a call for the moment the function exits.

**Python**

```python
with open("data.txt") as f:
    text = f.read()
```

**Go**

```go
f, err := os.Open("data.txt")
if err != nil {
	return err
}
defer f.Close()
```

The order of execution:

```go
work := func() {
	fmt.Println("open")
	defer fmt.Println("close") // runs when work returns, even after a panic
	fmt.Println("use")
}
work()

// Output:
// open
// use
// close
```

`defer` belongs to the function, not the block. Inside a loop of a thousand files, all thousand stay open until the function ends. Move the loop body into its own function.

## Data structures

| Python | Go | Key difference |
|---|---|---|
| `list` | `[]T` | one element type; slicing shares memory |
| `dict` | `map[K]V` | unordered; a missing key is not an error |
| `set` | `map[T]struct{}` | no dedicated type |
| `tuple` | a struct, or several return values | |
| `str` | `string` | a sequence of bytes, not characters |
| `bytes` / `bytearray` | `[]byte` | |
| `int` | `int`, `int64`, ... | fixed size; it overflows |
| `None` | `nil` or the zero value | `int` and `string` are never `nil` |
| `class` | a struct with methods | no inheritance |

### Numbers

A Python integer grows as large as it needs to. In Go the size is fixed, and overflow wraps around **without an error**. Division and remainder also give different answers for negative numbers.

**Python**

```python
print(127 + 1)  # 128
print(7 // 2, -7 // 2)  # 3 -4
print(-7 % 3)  # 2
print(7 / 2)  # 3.5
```

**Go**

```go
var small int8 = 127
small++
fmt.Println(small)          // -128
fmt.Println(7/2, -7/2)      // 3 -3
fmt.Println(-7 % 3)         // -1
fmt.Println(float64(7) / 2) // 3.5
```

Python rounds down and Go rounds toward zero. You also can't add an `int` to a `float64` directly; convert one of them first. Don't use `float` for money in either language.

### list and slice

A slice is three things: the address of an array, a length (`len`) and a capacity (`cap`). Once you know that, the rest of its behaviour makes sense.

**First difference: slicing does not copy.**

**Python**

```python
a = [1, 2, 3, 4]
b = a[:2]  # a new list
b[0] = 99
print(a)  # [1, 2, 3, 4]
```

**Go**

```go
a := []int{1, 2, 3, 4}
b := a[:2] // no copy: same memory
b[0] = 99
fmt.Println(a) // [99 2 3 4]

b = append(b, 100) // cap(b) is 4, so this overwrites a[2]
fmt.Println(a)     // [99 2 100 4]

c := slices.Clone(a[:2]) // what a[:2] means in Python
c[0] = 0
fmt.Println(a) // [99 2 100 4]
```

**Second difference: `append` returns the result.** If there isn't enough capacity, `append` builds a new array. So always write `s = append(s, x)`, and if a function appends to a slice, it has to return it.

```go
lost := func(s []int) { s = append(s, 4) }
kept := func(s []int) []int { return append(s, 4) }

nums := []int{1, 2, 3}
lost(nums)
fmt.Println(nums) // [1 2 3]
nums = kept(nums)
fmt.Println(nums) // [1 2 3 4]
```

| Python | Go |
|---|---|
| `[]` | `[]int{}` or `var s []int` |
| `xs.append(x)` | `xs = append(xs, x)` |
| `xs + ys` | `slices.Concat(xs, ys)` |
| `xs[-1]` | `xs[len(xs)-1]` |
| `x in xs` | `slices.Contains(xs, x)` |
| `xs == ys` | `slices.Equal(xs, ys)` |
| `xs.copy()` | `slices.Clone(xs)` |
| `[f(x) for x in xs]` | a `for` loop with `append` |
| `for i, x in enumerate(xs)` | `for i, x := range xs` |

There are no negative indexes, and going out of range panics. You can't compare two slices with `==` either; the code won't compile.

Sorting with a `key` looks like this:

**Python**

```python
books = [("Django", 30), ("Go", 20)]
books.sort(key=lambda b: b[1])
print(books[0][0])  # Go
```

**Go**

```go
type Book struct {
	Title string
	Price int
}
books := []Book{{"Django", 30}, {"Go", 20}}

slices.SortFunc(books, func(a, b Book) int { return cmp.Compare(a.Price, b.Price) })
fmt.Println(books[0].Title) // Go
```

### dict and map

**Python**

```python
stock = {"go": 3, "django": 0}
print(stock.get("rust", 0))  # 0
print("django" in stock)  # True
print("rust" in stock)  # False
```

**Go**

```go
stock := map[string]int{"go": 3, "django": 0}

fmt.Println(stock["rust"]) // 0
n, ok := stock["django"]
fmt.Println(n, ok) // 0 true
n, ok = stock["rust"]
fmt.Println(n, ok) // 0 false

stock["rust"]++ // works like defaultdict(int)
delete(stock, "go")
for _, k := range slices.Sorted(maps.Keys(stock)) { // map order is random
	fmt.Println(k, stock[k]) // django 0, then rust 1
}
```

- A missing key doesn't raise `KeyError`; you get the zero value. To tell "missing" from "zero", use the two-value form `v, ok := m[k]`.
- A `dict` keeps insertion order, but map iteration order is random and changes every time. Sort the keys.
- `var m map[string]int` is a `nil` map: reading gives zero and writing panics. Create it with `make(map[string]int)` or `map[string]int{}`.
- `m["a"].Price = 5` doesn't compile. Take the value out, change it and put it back, or store `map[string]*Book`.

### set and tuple

`struct{}` takes zero bytes, so this map only stores its keys:

```go
tags := map[string]struct{}{"go": {}, "web": {}}
tags["go"] = struct{}{} // already there
_, found := tags["web"]
fmt.Println(len(tags), found) // 2 true
```

For a multi-part key, where Python uses a `tuple`, use a struct. A struct can be a map key if all its fields are comparable:

```go
type Seat struct {
	Row    int
	Number int
}
taken := map[Seat]string{{Row: 1, Number: 4}: "Sara"}
fmt.Println(taken[Seat{Row: 1, Number: 4}]) // Sara
```

### Strings

Both languages have immutable strings. They differ in what they count: Python counts characters (code points) and Go counts UTF-8 bytes.

**Python**

```python
s = "café"
print(len(s))  # 4
print(len(s.encode()))  # 5
print(s[3])  # é
```

**Go**

```go
s := "café"
fmt.Println(len(s))                    // 5
fmt.Println(utf8.RuneCountInString(s)) // 4
fmt.Println(s[3])                      // 195
fmt.Println(string([]rune(s)[3]))      // é
```

With Persian text you'll always notice this, because each Persian letter is two bytes. `for i, r := range s` walks over characters, and `i` is the byte position. Gin's `min` and `max` tags also count characters, so they behave like Django's `max_length`.

To join many strings in a loop, use `strings.Builder` or `strings.Join`, the way you'd write `"".join(...)` in Python.

### Classes, structs and interfaces

A struct holds data, and its methods are defined outside it. There is no inheritance. An interface is a list of methods, and any type that has those methods fits, without declaring it anywhere.

**Python**

```python
from typing import Protocol

class Notifier(Protocol):
    def notify(self, text: str) -> str: ...

class SMS:
    def __init__(self, phone):
        self.phone = phone

    def notify(self, text):
        return f"SMS to {self.phone}: {text}"

def welcome(n: Notifier):
    return n.notify("welcome")

print(welcome(SMS("123")))  # SMS to 123: welcome
```

**Go**

```go
// prereq/prereq_test.go

// Notifier is satisfied by any type that has this method, like typing.Protocol.
type Notifier interface {
	Notify(text string) string
}

type SMS struct{ Phone string }

func (s SMS) Notify(text string) string { return "SMS to " + s.Phone + ": " + text }

func welcome(n Notifier) string { return n.Notify("welcome") }
```

```go
fmt.Println(welcome(SMS{Phone: "123"})) // SMS to 123: welcome
```

Unlike `Protocol`, the compiler checks this one. `any` is an interface with no methods, so it accepts everything.

The `(s SMS)` before the method name is `self`, and the copy rule applies here too: a method that needs to change the value must take `(s *SMS)`.

## Concurrency

### Goroutines, threads and asyncio

A goroutine is a function that runs at the same time as the rest of the program. Starting one takes one word: `go f()`.

| | Python thread | asyncio | Goroutine |
|---|---|---|---|
| Who schedules it | the operating system | the event loop | Go's own runtime |
| Uses several cores | no, because of the GIL | no | yes |
| Cost of each one | an operating system thread | a small object | about 2 KB of stack, which grows if needed |
| Usual count | tens to hundreds | thousands | thousands to hundreds of thousands |
| `async` and `await` | not needed | needed | not needed |
| CPU-heavy code | slows the others down | blocks the whole event loop | the others carry on using other cores |

The free-threaded build of Python, officially supported since 3.14, has no GIL, but the default build still does.

Go has no such thing as an "async function". You write ordinary line-by-line code. While a goroutine waits for the network, the runtime sets it aside and gives the operating system thread to another one. So Go doesn't need two separate libraries like `requests` and `httpx.AsyncClient`.

The runtime runs Go code in parallel on as many cores as you have. That number is called `GOMAXPROCS`, and since Go 1.25 it also respects the container's CPU limit on Linux.

### Waiting for results

When `main` ends, the program exits without waiting for any goroutine. You wait with a `WaitGroup`.

**Python**

```python
import asyncio

async def square(n):
    await asyncio.sleep(0.01)  # pretend this is a network call
    return n * n

async def main():
    results = await asyncio.gather(square(1), square(2), square(3))
    print(results)  # [1, 4, 9]

asyncio.run(main())
```

**Go**

```go
square := func(n int) int {
	time.Sleep(10 * time.Millisecond) // pretend this is a network call
	return n * n
}

nums := []int{1, 2, 3}
results := make([]int, len(nums))
var wg sync.WaitGroup
for i, n := range nums {
	wg.Go(func() { results[i] = square(n) }) // each goroutine has its own slot
}
wg.Wait()
fmt.Println(results) // [1 4 9]
```

`go f()` returns nothing. Either put each result in its own slot, as above, or send it over a channel. `wg.Go` arrived in Go 1.25; older code uses `wg.Add(1)` and `defer wg.Done()`.

If the tasks can fail, use [errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup) instead of `WaitGroup`: its `Wait` returns the first error.

### Channels

A channel is a safe queue between goroutines, similar to `queue.Queue`.

**Python**

```python
import queue
import threading

q = queue.Queue(maxsize=1)

def produce():
    for i in range(3):
        q.put(i)
    q.put(None)  # sentinel: no more items

threading.Thread(target=produce).start()
while (v := q.get()) is not None:
    print(v)
```

**Go**

```go
ch := make(chan int)
go func() {
	for i := range 3 {
		ch <- i // waits until someone receives
	}
	close(ch) // the sender closes
}()

for v := range ch { // ends when ch is closed
	fmt.Println(v)
}

// Output:
// 0
// 1
// 2
```

`queue.Queue()` with no argument is unlimited, but `make(chan int)` is the opposite and has no capacity at all: the sender waits until someone receives. `make(chan int, 10)` has ten slots.

| Operation | Open channel | Closed channel | `nil` channel |
|---|---|---|---|
| Send | waits if there's no room | panics | waits forever |
| Receive | waits if it's empty | remaining items first, then the zero value | waits forever |
| Close | closes it | panics | panics |

The sender closes the channel, not the receiver. You only need to close it when the receiver has to know the data is finished.

### Races and locks

When two goroutines touch the same variable at the same time and at least one of them writes, you have a data race. `count++` is three steps: read, add, write. Without a lock, some of the increments get lost.

**Go**

```go
var (
	mu    sync.Mutex
	wg    sync.WaitGroup
	count int
)
for range 1000 {
	wg.Go(func() {
		mu.Lock()
		defer mu.Unlock()
		count++
	})
}
wg.Wait()
fmt.Println(count) // 1000
```

- Python has this problem too: the GIL doesn't guarantee that `count += 1` runs in one piece. You hit it sooner in Go because the code really runs in parallel.
- Writing to a map from several goroutines is not safe. If the runtime notices, it kills the whole program with `concurrent map writes`, and `recover` can't save it.
- `sync.Mutex` is like `threading.Lock`. There is no equivalent of `RLock`: if the same goroutine locks twice, it gets stuck.
- For a simple counter, `atomic.Int64` is enough.

Run your tests with the race detector. It only finds races that happen during that run, so the test has to be truly concurrent:

```bash
go test -race ./...
```

### Timeouts and cancellation

In asyncio you can cancel a task from outside. In Go you can't stop a goroutine from outside. Instead you give it a `context`, and it has to listen to it.

**Python**

```python
import asyncio

async def main():
    try:
        async with asyncio.timeout(0.01):
            await asyncio.sleep(1)
    except TimeoutError:
        print("timed out")  # timed out

asyncio.run(main())
```

**Go**

```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
defer cancel()

select {
case <-time.After(time.Second):
	fmt.Println("done")
case <-ctx.Done():
	fmt.Println(ctx.Err()) // context deadline exceeded
}
```

`select` waits on several channels and runs the first one that is ready. You rarely write `select` yourself; you just pass `ctx` to the database query or HTTP request. By convention, `ctx` is a function's first argument.

Always write `defer cancel()`, so the timer and its resources are released early.

A goroutine that waits forever has leaked. The GC doesn't collect it, and its memory stays in use. Before you write any `go`, know how that goroutine will end.

### Errors and panics in goroutines

In Python, when a thread raises an error, only that thread dies. In Go, an unrecovered panic in any goroutine ends **the whole program**. `recover` also only works inside that same goroutine.

```go
go func() {
	defer func() {
		if r := recover(); r != nil {
			log.Println("welcome email:", r)
		}
	}()
	sendWelcome(email)
}()
```

## What this means in Gin

**1. Each request has its own goroutine.** Feel free to wait for the database in a handler; the other requests aren't held up. Nothing needs to become async.

**2. All requests share one memory.** Gunicorn starts several processes with separate memory. A Go program is usually one process that uses all the cores. So a global variable, or a field on your handler struct, is shared by every request and needs a lock if it changes:

```go
// prereq/prereq_test.go

// Hits counts requests per path. Every request shares this one value.
type Hits struct {
	mu    sync.Mutex
	count map[string]int
}

func (h *Hits) Handle(c *gin.Context) {
	h.mu.Lock()
	h.count[c.Request.URL.Path]++
	n := h.count[c.Request.URL.Path]
	h.mu.Unlock()
	c.JSON(http.StatusOK, gin.H{"hits": n})
}
```

If you run several copies of the service, each one has its own counter. Keep shared data in the database or Redis, as you would in Django.

**3. Share one `*gorm.DB`.** Behind it is a safe connection pool. The number of connections is unlimited by default, so set a limit yourself in production:

```go
sqlDB, err := db.DB()
if err != nil {
	log.Fatal(err)
}
sqlDB.SetMaxOpenConns(20)
```

**4. Pass `c.Request.Context()` to the database.** If the client disconnects, the query can be cancelled as well. This context is cancelled when the handler ends, so don't use it for background work.

**5. Don't take `c` into a goroutine.** Gin reuses it for the next request. Put the values you need in variables first.

**6. `gin.Recovery` only covers the request's own goroutine.** A panic in a goroutine you started brings the server down.

**7. A goroutine doesn't replace Celery.** It has no durable queue and no retries, and it dies with the program. Work that must not get lost needs a real queue.

## Test yourself

If you can answer these, you're ready for the [cheat sheet](Readme.md):

- Why does `for _, b := range books { b.Price = 0 }` change nothing? ([A variable is the value](#a-variable-is-the-value))
- Why do we write `s = append(s, x)`? ([list and slice](#list-and-slice))
- How do you tell a missing map key from one whose value is zero? ([dict and map](#dict-and-map))
- What is `len` of a four-letter Persian word? ([Strings](#strings))
- When does a map need a lock? ([Races and locks](#races-and-locks))
- What happens if a goroutine you started in a handler panics? ([Errors and panics in goroutines](#errors-and-panics-in-goroutines))

## Resources

- [A Tour of Go](https://go.dev/tour/)
- [Go Slices: usage and internals](https://go.dev/blog/slices-intro)
- [A Guide to the Go Garbage Collector](https://go.dev/doc/gc-guide)
- [The Go Memory Model](https://go.dev/ref/mem)
- [Go Concurrency Patterns: Context](https://go.dev/blog/context)
