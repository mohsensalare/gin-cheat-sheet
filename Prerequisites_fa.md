<div dir="rtl">

# پیش‌نیازها: Go برای پایتون‌کارها

[English](Prerequisites.md) | فارسی | [برگشت به چیت‌شیت](Readme_fa.md)

این صفحه چیزهایی را جمع کرده که در Go با پایتون فرق دارند و ندانستنشان بعداً باگ می‌سازد: حافظه، دیتااستراکچرها و همزمانی. سینتکس پایه را از [A Tour of Go](https://go.dev/tour/) یاد بگیرید و بعد اینجا را بخوانید.

همه‌ی مثال‌های خروجی‌دار اجرا شده‌اند. مثال‌های Go در [prereq/prereq_test.go](prereq/prereq_test.go) هستند و `go test ./prereq` خروجی‌شان را چک می‌کند. منظور از پایتون در این صفحه CPython است.

## فهرست مطالب

1. [مدیریت حافظه](#مدیریت-حافظه)
   - [متغیر یعنی مقدار](#متغیر-یعنی-مقدار)
   - [اشاره‌گر](#اشاره‌گر)
   - [Stack و heap](#stack-و-heap)
   - [Garbage collector](#garbage-collector)
   - [بستن منابع با defer](#بستن-منابع-با-defer)
2. [دیتااستراکچرها](#دیتااستراکچرها)
   - [عددها](#عددها)
   - [list و slice](#list-و-slice)
   - [dict و map](#dict-و-map)
   - [set و tuple](#set-و-tuple)
   - [رشته](#رشته)
   - [کلاس، struct و interface](#کلاس-struct-و-interface)
3. [همزمانی](#همزمانی)
   - [گوروتین، thread و asyncio](#گوروتین-thread-و-asyncio)
   - [منتظر نتیجه ماندن](#منتظر-نتیجه-ماندن)
   - [کانال](#کانال)
   - [Race و قفل](#race-و-قفل)
   - [Timeout و لغو](#timeout-و-لغو)
   - [خطا و panic در گوروتین](#خطا-و-panic-در-گوروتین)
4. [این‌ها در Gin یعنی چه](#این‌ها-در-gin-یعنی-چه)
5. [خودتان را بسنجید](#خودتان-را-بسنجید)

## مدیریت حافظه

### متغیر یعنی مقدار

در پایتون متغیر یک اسم است که به یک شیء اشاره می‌کند. `b = a` یک اسم دوم برای همان شیء می‌سازد.

**Python**

</div>

```python
class Book:
    def __init__(self, title):
        self.title = title

a = Book("Go")
b = a  # two names, one object
b.title = "Django"
print(a.title)  # Django
```

<div dir="rtl">

در Go متغیر خودِ مقدار را نگه می‌دارد. `b := a` یک struct کامل دیگر می‌سازد.

**Go**

</div>

```go
type Book struct{ Title string }

a := Book{Title: "Go"}
b := a // a full copy
b.Title = "Django"
fmt.Println(a.Title) // Go
```

<div dir="rtl">

پاس دادن به تابع هم همین است: Go همیشه کپی می‌دهد. ولی کپیِ بعضی نوع‌ها هنوز به داده‌ی مشترک اشاره می‌کند:

| نوع | بعد از `b := a` |
|---|---|
| عدد، `bool`، آرایه، struct | مستقل از هم |
| `string` | مستقل؛ رشته تغییرناپذیر است |
| slice | طول جدا، ولی عناصر مشترک |
| map، کانال، اشاره‌گر | هر دو به یک چیز اشاره می‌کنند |

کپی struct سطحی است. اگر فیلدی slice یا map باشد، داده‌ی آن فیلد بین دو کپی مشترک می‌ماند.

همین رفتار در حلقه هم هست و تقریباً همه یک بار در آن می‌افتند:

</div>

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

<div dir="rtl">

### اشاره‌گر

وقتی می‌خواهید تابع اصلِ مقدار را تغییر دهد، آدرسش را می‌دهید. `&book` یعنی آدرسِ `book`، و `*Book` یعنی نوعِ «آدرسِ یک Book».

**Go**

</div>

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

<div dir="rtl">

- اشاره‌گر خالی `nil` است. خواندن فیلد از آن panic می‌دهد، مثل `AttributeError` روی `None`.
- اشاره‌گر راه نشان دادن «مقدار ندارد» هم هست: `*int` می‌تواند `nil` باشد، ولی `int` همیشه یک عدد است.
- مقایسه‌ی دو اشاره‌گر با `==` مثل `is` در پایتون است. مقایسه‌ی دو struct با `==` فیلدها را مقایسه می‌کند.
- حساب روی اشاره‌گر، آن‌طور که در C هست، در Go معمولی وجود ندارد.

### Stack و heap

در CPython همه‌ی اشیا روی heap هستند. در Go کامپایلر برای هر مقدار تصمیم می‌گیرد: اگر بعد از تمام شدن تابع هنوز لازم باشد به heap می‌رود، وگرنه معمولاً روی stack می‌ماند و با تمام شدن تابع بدون هزینه آزاد می‌شود. اسم این تحلیل escape analysis است.

</div>

```go
func NewBook() *Book {
	b := Book{Title: "Go"}
	return &b // safe: the compiler moves b to the heap
}
```

<div dir="rtl">

این کد برخلاف C امن است. شما `malloc` و `free` صدا نمی‌زنید. اگر کنجکاو شدید، `go build -gcflags=-m` تصمیم کامپایلر را نشان می‌دهد.

چیدمان حافظه هم فرق دارد. یک لیست پایتون آرایه‌ای از آدرس‌هاست، ولی یک slice خودِ مقدارها را کنار هم نگه می‌دارد:

</div>

```text
Python list                      Go []int64

[ ptr | ptr | ptr ]              { ptr, len=3, cap=3 }
   |     |     |                    |
   v     v     v                    v
  int   int   int                [ 1 | 2 | 3 ]

8 bytes per pointer              8 bytes per number
+ 28 bytes per int object
```

<div dir="rtl">

پس یک میلیون عدد متمایز در پایتون حدود ۳۶ مگابایت می‌شود و در `[]int64` حدود ۸ مگابایت. خواندنش هم برای CPU سریع‌تر است، چون داده پشت سر هم است.

</div>

```go
type Point struct{ X, Y int64 }

fmt.Println(unsafe.Sizeof(int64(1)))      // 8
fmt.Println(unsafe.Sizeof(Point{}))       // 16
fmt.Println(unsafe.Sizeof([1000]Point{})) // 16000
```

<div dir="rtl">

### Garbage collector

هر دو زبان حافظه را خودکار آزاد می‌کنند، ولی زمانش فرق دارد.

| | CPython | Go |
|---|---|---|
| روش | شمارش ارجاع، به‌علاوه‌ی یک GC برای حلقه‌ها | Mark and sweep، همزمان با اجرای برنامه |
| زمان آزاد شدن | معمولاً همان لحظه که آخرین ارجاع از بین برود | یک وقتی بعداً |
| تنظیم | ماژول `gc` | `GOGC` و `GOMEMLIMIT` |

دو نتیجه‌ی عملی:

- برای بستن فایل و اتصال هیچ‌وقت به GC تکیه نکنید. بخش بعد همین است.
- در کانتینر، `GOMEMLIMIT` را کمی کمتر از سقف حافظه بگذارید؛ مثلاً `900MiB` برای سقف ۱ گیگابایت. پیش‌فرض محدودیتی ندارد و GC از سقف کانتینر خبر ندارد. این سقف نرم است: GC را پرکارتر می‌کند، ولی جلوی نشت حافظه را نمی‌گیرد.

### بستن منابع با defer

`defer` کار `with` و `finally` را می‌کند: فراخوانی را برای لحظه‌ی خروج از تابع کنار می‌گذارد.

**Python**

</div>

```python
with open("data.txt") as f:
    text = f.read()
```

<div dir="rtl">

**Go**

</div>

```go
f, err := os.Open("data.txt")
if err != nil {
	return err
}
defer f.Close()
```

<div dir="rtl">

ترتیب اجرا:

</div>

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

<div dir="rtl">

`defer` به تابع وصل است، نه به بلوک. اگر داخل یک حلقه‌ی هزارتایی بنویسیدش، هزار فایل تا آخر تابع باز می‌مانند. بدنه‌ی حلقه را به یک تابع جدا ببرید.

## دیتااستراکچرها

| پایتون | Go | تفاوت مهم |
|---|---|---|
| `list` | `[]T` | یک نوع عنصر؛ برش، حافظه را شریک می‌شود |
| `dict` | `map[K]V` | ترتیب ندارد؛ کلید ناموجود خطا نمی‌دهد |
| `set` | `map[T]struct{}` | نوع جدا ندارد |
| `tuple` | struct یا چند مقدار بازگشتی | |
| `str` | `string` | دنباله‌ی بایت است، نه کاراکتر |
| `bytes` / `bytearray` | `[]byte` | |
| `int` | `int`، `int64`، ... | اندازه‌ی ثابت؛ سرریز می‌کند |
| `None` | `nil` یا مقدار صفر | `int` و `string` هیچ‌وقت `nil` نیستند |
| `class` | struct به‌همراه متد | ارث‌بری ندارد |

### عددها

عدد صحیح پایتون هر قدر لازم باشد بزرگ می‌شود. در Go اندازه ثابت است و سرریز **بدون خطا** دور می‌زند. تقسیم و باقی‌مانده‌ی عدد منفی هم جواب دیگری می‌دهد.

**Python**

</div>

```python
print(127 + 1)  # 128
print(7 // 2, -7 // 2)  # 3 -4
print(-7 % 3)  # 2
print(7 / 2)  # 3.5
```

<div dir="rtl">

**Go**

</div>

```go
var small int8 = 127
small++
fmt.Println(small)          // -128
fmt.Println(7/2, -7/2)      // 3 -3
fmt.Println(-7 % 3)         // -1
fmt.Println(float64(7) / 2) // 3.5
```

<div dir="rtl">

پایتون به سمت پایین گرد می‌کند و Go به سمت صفر. `int` و `float64` را هم نمی‌شود مستقیم با هم جمع زد؛ اول باید یکی را تبدیل کنید. برای پول در هر دو زبان از `float` استفاده نکنید.

### list و slice

slice سه چیز است: آدرس یک آرایه، طول (`len`) و ظرفیت (`cap`). این را که بدانید، بقیه‌ی رفتارهایش عجیب نیست.

**فرق اول: برش زدن کپی نمی‌کند.**

**Python**

</div>

```python
a = [1, 2, 3, 4]
b = a[:2]  # a new list
b[0] = 99
print(a)  # [1, 2, 3, 4]
```

<div dir="rtl">

**Go**

</div>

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

<div dir="rtl">

**فرق دوم: `append` نتیجه را برمی‌گرداند.** اگر ظرفیت کافی نباشد، `append` آرایه‌ی تازه‌ای می‌سازد. برای همین همیشه بنویسید `s = append(s, x)`، و اگر تابعی به slice اضافه می‌کند، باید آن را برگرداند.

</div>

```go
lost := func(s []int) { s = append(s, 4) }
kept := func(s []int) []int { return append(s, 4) }

nums := []int{1, 2, 3}
lost(nums)
fmt.Println(nums) // [1 2 3]
nums = kept(nums)
fmt.Println(nums) // [1 2 3 4]
```

<div dir="rtl">

| پایتون | Go |
|---|---|
| `[]` | `[]int{}` یا `var s []int` |
| `xs.append(x)` | `xs = append(xs, x)` |
| `xs + ys` | `slices.Concat(xs, ys)` |
| `xs[-1]` | `xs[len(xs)-1]` |
| `x in xs` | `slices.Contains(xs, x)` |
| `xs == ys` | `slices.Equal(xs, ys)` |
| `xs.copy()` | `slices.Clone(xs)` |
| `[f(x) for x in xs]` | حلقه‌ی `for` با `append` |
| `for i, x in enumerate(xs)` | `for i, x := range xs` |

اندیس منفی وجود ندارد و خارج شدن از محدوده panic می‌دهد. با `==` هم نمی‌شود دو slice را مقایسه کرد؛ کد کامپایل نمی‌شود.

مرتب‌سازی با `key` این شکلی می‌شود:

**Python**

</div>

```python
books = [("Django", 30), ("Go", 20)]
books.sort(key=lambda b: b[1])
print(books[0][0])  # Go
```

<div dir="rtl">

**Go**

</div>

```go
type Book struct {
	Title string
	Price int
}
books := []Book{{"Django", 30}, {"Go", 20}}

slices.SortFunc(books, func(a, b Book) int { return cmp.Compare(a.Price, b.Price) })
fmt.Println(books[0].Title) // Go
```

<div dir="rtl">

### dict و map

**Python**

</div>

```python
stock = {"go": 3, "django": 0}
print(stock.get("rust", 0))  # 0
print("django" in stock)  # True
print("rust" in stock)  # False
```

<div dir="rtl">

**Go**

</div>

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

<div dir="rtl">

- کلید ناموجود `KeyError` نمی‌دهد؛ مقدار صفر برمی‌گردد. برای تشخیص «نیست» از «صفر است» شکل دومقداری `v, ok := m[k]` را بنویسید.
- `dict` ترتیب درج را نگه می‌دارد، ولی ترتیب پیمایش map تصادفی است و هر بار عوض می‌شود. کلیدها را مرتب کنید.
- `var m map[string]int` یک map از نوع `nil` است: خواندنش صفر می‌دهد و نوشتن در آن panic. با `make(map[string]int)` یا `map[string]int{}` بسازیدش.
- `m["a"].Price = 5` کامپایل نمی‌شود. مقدار را بیرون بیاورید، عوضش کنید و برگردانید، یا `map[string]*Book` نگه دارید.

### set و tuple

`struct{}` صفر بایت جا می‌گیرد، پس map زیر فقط کلیدها را نگه می‌دارد:

</div>

```go
tags := map[string]struct{}{"go": {}, "web": {}}
tags["go"] = struct{}{} // already there
_, found := tags["web"]
fmt.Println(len(tags), found) // 2 true
```

<div dir="rtl">

برای کلید چندتایی، که در پایتون `tuple` است، struct بگذارید. struct اگر همه‌ی فیلدهایش قابل مقایسه باشند، می‌تواند کلید map باشد:

</div>

```go
type Seat struct {
	Row    int
	Number int
}
taken := map[Seat]string{{Row: 1, Number: 4}: "Sara"}
fmt.Println(taken[Seat{Row: 1, Number: 4}]) // Sara
```

<div dir="rtl">

### رشته

هر دو زبان رشته‌ی تغییرناپذیر دارند. فرقشان در واحد شمارش است: پایتون کاراکتر (code point) می‌شمارد و Go بایتِ UTF-8.

**Python**

</div>

```python
s = "café"
print(len(s))  # 4
print(len(s.encode()))  # 5
print(s[3])  # é
```

<div dir="rtl">

**Go**

</div>

```go
s := "café"
fmt.Println(len(s))                    // 5
fmt.Println(utf8.RuneCountInString(s)) // 4
fmt.Println(s[3])                      // 195
fmt.Println(string([]rune(s)[3]))      // é
```

<div dir="rtl">

برای متن فارسی این فرق همیشه دیده می‌شود، چون هر حرف فارسی دو بایت است. `for i, r := range s` روی کاراکترها می‌چرخد و `i` شماره‌ی بایت است. تگ‌های `min` و `max` در Gin هم کاراکتر می‌شمارند، پس رفتارشان مثل `max_length` جنگو است.

برای چسباندن تعداد زیادی رشته در حلقه از `strings.Builder` یا `strings.Join` استفاده کنید، همان‌طور که در پایتون `"".join(...)` می‌نوشتید.

### کلاس، struct و interface

struct داده را نگه می‌دارد و متدها بیرون از آن تعریف می‌شوند. ارث‌بری وجود ندارد. interface فهرستی از متدهاست و هر نوعی که آن متدها را داشته باشد قبول است، بدون اینکه جایی اعلام کند.

**Python**

</div>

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

<div dir="rtl">

**Go**

</div>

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

<div dir="rtl">

فرقش با `Protocol` این است که کامپایلر چکش می‌کند. `any` هم یک interface بدون متد است و هر چیزی را قبول می‌کند.

`(s SMS)` قبل از اسم متد همان `self` است و قانون کپی اینجا هم هست: متدی که باید مقدار را تغییر دهد، باید `(s *SMS)` بگیرد.

## همزمانی

### گوروتین، thread و asyncio

گوروتین تابعی است که همزمان با بقیه‌ی برنامه اجرا می‌شود. نوشتنش یک کلمه است: `go f()`.

| | thread پایتون | asyncio | گوروتین |
|---|---|---|---|
| چه کسی زمان‌بندی می‌کند | سیستم‌عامل | event loop | runtime خود Go |
| استفاده از چند هسته | نه، به‌خاطر GIL | نه | بله |
| هزینه‌ی هر واحد | یک thread سیستم‌عامل | یک شیء کوچک | حدود ۲ کیلوبایت stack که در صورت نیاز بزرگ می‌شود |
| تعداد معمول | ده‌ها تا صدها | هزاران | هزاران تا صدها هزار |
| `async` و `await` | لازم نیست | لازم است | لازم نیست |
| کد سنگین CPU | بقیه را کند می‌کند | کل event loop را نگه می‌دارد | بقیه روی هسته‌های دیگر ادامه می‌دهند |

نسخه‌ی free-threaded پایتون، که از ۳.۱۴ رسماً پشتیبانی می‌شود، GIL ندارد، ولی نسخه‌ی پیش‌فرض هنوز آن را دارد.

چیزی به اسم «تابع async» در Go نداریم. کد را معمولی و خط‌به‌خط می‌نویسید. وقتی گوروتین منتظر شبکه است، runtime آن را کنار می‌گذارد و thread سیستم‌عامل را به گوروتین دیگری می‌دهد. پس `requests` و `httpx.AsyncClient` در Go دو کتابخانه‌ی جدا نیستند.

runtime به تعداد هسته‌ها کد Go را موازی اجرا می‌کند. اسم این عدد `GOMAXPROCS` است و از Go 1.25 روی لینوکس سقف CPU کانتینر را هم رعایت می‌کند.

### منتظر نتیجه ماندن

وقتی `main` تمام شود، برنامه بسته می‌شود و منتظر هیچ گوروتینی نمی‌ماند. با `WaitGroup` صبر می‌کنید.

**Python**

</div>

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

<div dir="rtl">

**Go**

</div>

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

<div dir="rtl">

`go f()` چیزی برنمی‌گرداند. نتیجه را یا در خانه‌ی مخصوص خودش می‌گذارید، مثل بالا، یا از کانال می‌فرستید. `wg.Go` از Go 1.25 آمده است؛ در کدهای قدیمی‌تر `wg.Add(1)` و `defer wg.Done()` می‌بینید.

اگر کارها ممکن است خطا بدهند، به‌جای `WaitGroup` از [errgroup](https://pkg.go.dev/golang.org/x/sync/errgroup) استفاده کنید: `Wait` آن اولین خطا را برمی‌گرداند.

### کانال

کانال یک صف امن بین گوروتین‌هاست، شبیه `queue.Queue`.

**Python**

</div>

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

<div dir="rtl">

**Go**

</div>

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

<div dir="rtl">

`queue.Queue()` بدون آرگومان نامحدود است، ولی `make(chan int)` برعکس، هیچ ظرفیتی ندارد: فرستنده می‌ایستد تا کسی بگیرد. `make(chan int, 10)` ده جا دارد.

| کار | کانال باز | کانال بسته | کانال `nil` |
|---|---|---|---|
| فرستادن | اگر جا نباشد می‌ایستد | panic | تا ابد می‌ایستد |
| گرفتن | اگر خالی باشد می‌ایستد | اول باقی‌مانده‌ها، بعد مقدار صفر | تا ابد می‌ایستد |
| بستن | بسته می‌شود | panic | panic |

کانال را فرستنده می‌بندد، نه گیرنده. بستن فقط وقتی لازم است که گیرنده باید بفهمد داده تمام شده است.

### Race و قفل

وقتی دو گوروتین همزمان به یک متغیر دست بزنند و دست‌کم یکی بنویسد، data race دارید. `count++` سه کار است: خواندن، جمع، نوشتن. بدون قفل، بعضی از افزایش‌ها گم می‌شوند.

**Go**

</div>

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

<div dir="rtl">

- این مشکل در پایتون هم هست: GIL تضمین نمی‌کند که `count += 1` یک‌تکه اجرا شود. در Go زودتر به آن می‌خورید، چون کدها واقعاً موازی اجرا می‌شوند.
- map برای نوشتن همزمان امن نیست. اگر runtime متوجه شود، کل برنامه را با `concurrent map writes` می‌بندد و `recover` هم نجاتش نمی‌دهد.
- `sync.Mutex` مثل `threading.Lock` است. معادلی برای `RLock` وجود ندارد: اگر همان گوروتین دو بار قفل کند، گیر می‌کند.
- برای یک شمارنده‌ی ساده `atomic.Int64` کافی است.

تست‌ها را با race detector اجرا کنید. فقط raceهایی را پیدا می‌کند که در همان اجرا رخ بدهند، پس تست باید واقعاً همزمان باشد:

</div>

```bash
go test -race ./...
```

<div dir="rtl">

### Timeout و لغو

در asyncio می‌شود یک task را از بیرون لغو کرد. در Go نمی‌شود یک گوروتین را از بیرون متوقف کرد. به‌جایش یک `context` به آن می‌دهید و خودش باید به آن گوش کند.

**Python**

</div>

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

<div dir="rtl">

**Go**

</div>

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

<div dir="rtl">

`select` منتظر چند کانال می‌ماند و اولی که آماده شد اجرا می‌شود. معمولاً خودتان `select` نمی‌نویسید؛ فقط `ctx` را به کوئری دیتابیس یا درخواست HTTP می‌دهید. طبق قرارداد، `ctx` اولین آرگومان تابع است.

`defer cancel()` را همیشه بنویسید تا تایمر و منابع آن زودتر آزاد شوند.

گوروتینی که تا ابد منتظر بماند نشت کرده است. GC آن را جمع نمی‌کند و حافظه‌اش می‌ماند. قبل از نوشتن هر `go`، بدانید آن گوروتین چطور تمام می‌شود.

### خطا و panic در گوروتین

در پایتون اگر thread خطا بدهد، فقط همان thread می‌میرد. در Go یک panic گرفته‌نشده در هر گوروتینی **کل برنامه** را می‌بندد. `recover` هم فقط در همان گوروتین کار می‌کند.

</div>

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

<div dir="rtl">

## این‌ها در Gin یعنی چه

**۱. هر درخواست گوروتین خودش را دارد.** در هندلر راحت منتظر دیتابیس بمانید؛ بقیه‌ی درخواست‌ها معطل نمی‌شوند. لازم نیست چیزی را async کنید.

**۲. همه‌ی درخواست‌ها یک حافظه دارند.** Gunicorn چند پروسه می‌سازد که حافظه‌شان جداست. برنامه‌ی Go معمولاً یک پروسه است که همه‌ی هسته‌ها را استفاده می‌کند. پس متغیر سراسری یا فیلد struct هندلر بین همه‌ی درخواست‌ها مشترک است و اگر عوض می‌شود، قفل می‌خواهد:

</div>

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

<div dir="rtl">

اگر چند نسخه از سرویس را بالا بیاورید، این شمارنده برای هر نسخه جداست. داده‌ی مشترک را، مثل جنگو، در دیتابیس یا Redis بگذارید.

**۳. `*gorm.DB` را مشترک استفاده کنید.** پشت آن یک connection pool امن است. تعداد اتصال‌ها پیش‌فرض محدود نیست، پس در پروداکشن خودتان سقف بگذارید:

</div>

```go
sqlDB, err := db.DB()
if err != nil {
	log.Fatal(err)
}
sqlDB.SetMaxOpenConns(20)
```

<div dir="rtl">

**۴. `c.Request.Context()` را به دیتابیس بدهید.** اگر کلاینت قطع شود، کوئری هم می‌تواند لغو شود. وقتی هندلر تمام شود این context لغو می‌شود، پس برای کار پس‌زمینه از آن استفاده نکنید.

**۵. `c` را به گوروتین نبرید.** Gin آن را برای درخواست بعدی دوباره استفاده می‌کند. مقدارهای لازم را قبلش در متغیر بگذارید.

**۶. `gin.Recovery` فقط گوروتینِ خود درخواست را می‌پوشاند.** panic داخل گوروتینی که خودتان ساخته‌اید سرور را می‌خواباند.

**۷. گوروتین جای Celery نیست.** صف ماندگار و تلاش مجدد ندارد و با بسته شدن برنامه از بین می‌رود. برای کاری که نباید گم شود، صف واقعی لازم است.

## خودتان را بسنجید

اگر جواب این‌ها را می‌دانید، برای [چیت‌شیت](Readme_fa.md) آماده‌اید:

- چرا `for _, b := range books { b.Price = 0 }` چیزی را عوض نمی‌کند؟ ([متغیر یعنی مقدار](#متغیر-یعنی-مقدار))
- چرا می‌نویسیم `s = append(s, x)`؟ ([list و slice](#list-و-slice))
- چطور می‌فهمید کلیدی در map نیست یا مقدارش صفر است؟ ([dict و map](#dict-و-map))
- `len` یک کلمه‌ی چهارحرفی فارسی چند است؟ ([رشته](#رشته))
- چه وقت یک map قفل می‌خواهد؟ ([Race و قفل](#race-و-قفل))
- اگر گوروتینی که در هندلر ساخته‌اید panic کند، چه می‌شود؟ ([خطا و panic در گوروتین](#خطا-و-panic-در-گوروتین))

## منابع

- [A Tour of Go](https://go.dev/tour/)
- [Go Slices: usage and internals](https://go.dev/blog/slices-intro)
- [A Guide to the Go Garbage Collector](https://go.dev/doc/gc-guide)
- [The Go Memory Model](https://go.dev/ref/mem)
- [Go Concurrency Patterns: Context](https://go.dev/blog/context)

</div>
