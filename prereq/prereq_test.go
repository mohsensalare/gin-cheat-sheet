// Package prereq holds the Go examples from Prerequisites.md.
// "go test ./prereq" runs each one and checks the printed output.
package prereq

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
	"unsafe"

	"github.com/gin-gonic/gin"
)

func Example_copy() {
	type Book struct{ Title string }

	a := Book{Title: "Go"}
	b := a // a full copy
	b.Title = "Django"
	fmt.Println(a.Title) // Go

	// Output:
	// Go
}

func Example_pointer() {
	type Book struct{ Title string }

	byValue := func(b Book) { b.Title = "changed" }
	byPointer := func(b *Book) { b.Title = "changed" }

	book := Book{Title: "Go"}
	byValue(book)
	fmt.Println(book.Title) // Go
	byPointer(&book)
	fmt.Println(book.Title) // changed

	// Output:
	// Go
	// changed
}

func Example_rangeCopy() {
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

	// Output:
	// [{10} {20}]
	// [{0} {0}]
}

func Example_size() {
	type Point struct{ X, Y int64 }

	fmt.Println(unsafe.Sizeof(int64(1)))      // 8
	fmt.Println(unsafe.Sizeof(Point{}))       // 16
	fmt.Println(unsafe.Sizeof([1000]Point{})) // 16000

	// Output:
	// 8
	// 16
	// 16000
}

func Example_defer() {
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
}

func Example_numbers() {
	var small int8 = 127
	small++
	fmt.Println(small)          // -128
	fmt.Println(7/2, -7/2)      // 3 -3
	fmt.Println(-7 % 3)         // -1
	fmt.Println(float64(7) / 2) // 3.5

	// Output:
	// -128
	// 3 -3
	// -1
	// 3.5
}

func Example_sliceShares() {
	a := []int{1, 2, 3, 4}
	b := a[:2] // no copy: same memory
	b[0] = 99
	fmt.Println(a) // [99 2 3 4]

	b = append(b, 100) // cap(b) is 4, so this overwrites a[2]
	fmt.Println(a)     // [99 2 100 4]

	c := slices.Clone(a[:2]) // what a[:2] means in Python
	c[0] = 0
	fmt.Println(a) // [99 2 100 4]

	// Output:
	// [99 2 3 4]
	// [99 2 100 4]
	// [99 2 100 4]
}

func Example_sliceAppend() {
	lost := func(s []int) { s = append(s, 4) }
	kept := func(s []int) []int { return append(s, 4) }

	nums := []int{1, 2, 3}
	lost(nums)
	fmt.Println(nums) // [1 2 3]
	nums = kept(nums)
	fmt.Println(nums) // [1 2 3 4]

	// Output:
	// [1 2 3]
	// [1 2 3 4]
}

func Example_mapBasics() {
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

	// Output:
	// 0
	// 0 true
	// 0 false
	// django 0
	// rust 1
}

func Example_set() {
	tags := map[string]struct{}{"go": {}, "web": {}}
	tags["go"] = struct{}{} // already there
	_, found := tags["web"]
	fmt.Println(len(tags), found) // 2 true

	// Output:
	// 2 true
}

func Example_structKey() {
	type Seat struct {
		Row    int
		Number int
	}
	taken := map[Seat]string{{Row: 1, Number: 4}: "Sara"}
	fmt.Println(taken[Seat{Row: 1, Number: 4}]) // Sara

	// Output:
	// Sara
}

func Example_strings() {
	s := "café"
	fmt.Println(len(s))                    // 5
	fmt.Println(utf8.RuneCountInString(s)) // 4
	fmt.Println(s[3])                      // 195
	fmt.Println(string([]rune(s)[3]))      // é

	// Output:
	// 5
	// 4
	// 195
	// é
}

// Notifier is satisfied by any type that has this method, like typing.Protocol.
type Notifier interface {
	Notify(text string) string
}

type SMS struct{ Phone string }

func (s SMS) Notify(text string) string { return "SMS to " + s.Phone + ": " + text }

func welcome(n Notifier) string { return n.Notify("welcome") }

func Example_interface() {
	fmt.Println(welcome(SMS{Phone: "123"})) // SMS to 123: welcome

	// Output:
	// SMS to 123: welcome
}

func Example_sort() {
	type Book struct {
		Title string
		Price int
	}
	books := []Book{{"Django", 30}, {"Go", 20}}

	slices.SortFunc(books, func(a, b Book) int { return cmp.Compare(a.Price, b.Price) })
	fmt.Println(books[0].Title) // Go

	// Output:
	// Go
}

func Example_gather() {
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

	// Output:
	// [1 4 9]
}

func Example_channel() {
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
}

func Example_mutex() {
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

	// Output:
	// 1000
}

func Example_timeout() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	select {
	case <-time.After(time.Second):
		fmt.Println("done")
	case <-ctx.Done():
		fmt.Println(ctx.Err()) // context deadline exceeded
	}

	// Output:
	// context deadline exceeded
}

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

func TestHitsIsSafeUnderLoad(t *testing.T) {
	gin.SetMode(gin.TestMode)
	hits := &Hits{count: map[string]int{}}
	r := gin.New()
	r.GET("/", hits.Handle)

	var wg sync.WaitGroup
	for range 200 {
		wg.Go(func() { r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil)) })
	}
	wg.Wait()
	if hits.count["/"] != 200 {
		t.Errorf("got %d hits, want 200", hits.count["/"])
	}
}
