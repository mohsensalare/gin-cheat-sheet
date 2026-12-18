<div dir="rtl">

# چیت‌شیت Gin برای جنگوکارها

[English](Readme.md) | فارسی

[نسخه‌ی وب با دارک مود](https://mohsensalare.github.io/gin-cheat-sheet/#fa) (فایلش: [index.html](index.html)). بعد از تغییر README، با `uv run web/build.py` دوباره بسازیدش.

این راهنما همان API فروشگاه کتاب را که در [drf-cheat-sheet](https://github.com/mohsensalare/drf-cheat-sheet) با DRF ساختیم، با Gin می‌سازد. اول کد پایتون را می‌بینید و بلافاصله زیرش معادل Go را.

کدهای Go از فایل‌های همین ریپو آمده‌اند، پس می‌توانید پروژه را اجرا کنید، تغییرش بدهید و تست‌هایش را بزنید. برای کوتاهی، `import`ها در متن حذف شده‌اند.

## فهرست مطالب

1. [پیش‌نیازها](#پیش‌نیازها)
2. [نقشه‌ی ذهنی](#نقشه‌ی-ذهنی)
3. [پنج نکته‌ی Go قبل از شروع](#پنج-نکته‌ی-go-قبل-از-شروع)
4. [راه‌اندازی پروژه](#راه‌اندازی-پروژه)
5. [مدل‌ها](#مدل‌ها)
   - [کوئری‌ها](#کوئری‌ها)
6. [سریالایزرها](#سریالایزرها)
   - [سریالایزر پایه](#سریالایزر-پایه)
   - [ModelSerializer](#modelserializer)
   - [سریالایزر تودرتو](#سریالایزر-تودرتو)
   - [اعتبارسنجی](#اعتبارسنجی)
7. [ویوها](#ویوها)
   - [Function-Based Views](#function-based-views)
   - [Class-Based Views](#class-based-views)
   - [مدیریت خطا](#مدیریت-خطا)
8. [Generic Views](#generic-views)
9. [ViewSet و Router](#viewset-و-router)
10. [Middleware](#middleware)
11. [احراز هویت](#احراز-هویت)
    - [توکن دیتابیسی](#توکن-دیتابیسی)
    - [JWT](#jwt)
    - [Permission](#permission)
12. [صفحه‌بندی](#صفحه‌بندی)
13. [فیلتر](#فیلتر)
14. [تست](#تست)
15. [اشتباه‌های رایج جنگوکارها](#اشتباه‌های-رایج-جنگوکارها)
16. [کی کدام را انتخاب کنیم](#کی-کدام-را-انتخاب-کنیم)

## پیش‌نیازها

فرض این راهنما این است که Django و DRF را بلدید و با HTTP و REST آشنا هستید. لازم نیست قبلاً Go نوشته باشید، ولی این‌ها را بدانید. همه در صفحه‌ی جدای [پیش‌نیازها: Go برای پایتون‌کارها](Prerequisites_fa.md) با مثال پایتون و Go آمده‌اند.

| موضوع | چرا لازم است |
|---|---|
| [کپی شدن مقدارها](Prerequisites_fa.md#متغیر-یعنی-مقدار) | `b := a` در Go یک struct تازه می‌سازد |
| [اشاره‌گر](Prerequisites_fa.md#اشاره‌گر) | `bind(c, &in)` و `db.First(&book)` بدون آن کار نمی‌کنند |
| [Stack و heap](Prerequisites_fa.md#stack-و-heap) و [Garbage collector](Prerequisites_fa.md#garbage-collector) | حافظه چه وقت و چطور آزاد می‌شود |
| [defer](Prerequisites_fa.md#بستن-منابع-با-defer) | جای `with` و `finally` |
| [عددها](Prerequisites_fa.md#عددها) | عدد صحیح بدون خطا سرریز می‌کند |
| [slice](Prerequisites_fa.md#list-و-slice) | شبیه `list` است، ولی برشش حافظه را شریک می‌شود |
| [map](Prerequisites_fa.md#dict-و-map) و [set](Prerequisites_fa.md#set-و-tuple) | ترتیب ندارد و کلید ناموجود خطا نمی‌دهد |
| [رشته](Prerequisites_fa.md#رشته) | `len` بایت می‌شمارد، نه حرف |
| [struct و interface](Prerequisites_fa.md#کلاس-struct-و-interface) | جای کلاس و `Protocol` |
| [گوروتین](Prerequisites_fa.md#گوروتین-thread-و-asyncio) و [کانال](Prerequisites_fa.md#کانال) | همزمانی بدون `async` و `await` |
| [Race و قفل](Prerequisites_fa.md#race-و-قفل) | همه‌ی درخواست‌ها یک حافظه‌ی مشترک دارند |
| [Context](Prerequisites_fa.md#timeout-و-لغو) | timeout و لغو کوئری |
| [panic در گوروتین](Prerequisites_fa.md#خطا-و-panic-در-گوروتین) | می‌تواند کل سرور را ببندد |

اگر وقتتان کم است، اول اشاره‌گر، slice، map و race را بخوانید.

## نقشه‌ی ذهنی

جنگو همه چیز را با خودش دارد. Gin فقط روتر، middleware و خواندن و نوشتن JSON است. بقیه را خودتان انتخاب می‌کنید؛ اینجا ORM ما GORM است.

| Django / DRF | اینجا |
|---|---|
| `models.Model` | struct به‌همراه GORM |
| `Serializer` برای ورودی | struct با تگ `binding` |
| `Serializer` برای خروجی | یک struct دیگر با تگ `json` |
| `request.data` و `is_valid()` | `c.ShouldBindJSON(&in)` |
| `request.query_params["page"]` | `c.Query("page")` |
| `kwargs["pk"]` | `c.Param("id")` |
| `request.headers` | `c.GetHeader("Authorization")` |
| `request.user` | `c.GetUint("userID")` (خودمان در middleware می‌گذاریم) |
| `Response(data, status=201)` | `c.JSON(201, data)` |
| `urls.py` و `include()` | `r.Group("/api")` |
| `permission_classes` | middleware روی گروه |
| `ModelViewSet` | وجود ندارد؛ با generics می‌سازیم |
| `settings.py` | متغیر محیطی و آرگومان تابع |
| `manage.py runserver` / Gunicorn | `go run .` / همان فایل باینری |

## پنج نکته‌ی Go قبل از شروع

**۱. خطا یک مقدار است.** در Go از `try/except` خبری نیست. تابع خطا را برمی‌گرداند و شما همان‌جا چکش می‌کنید.

</div>

```python
try:
    book = Book.objects.get(pk=1)
except Book.DoesNotExist:
    return Response(status=404)
```

```go
var book Book
if err := db.First(&book, 1).Error; err != nil {
	c.Status(404)
	return
}
```

<div dir="rtl">

**۲. `&` یعنی «آدرسِ این متغیر».** وقتی `&book` را می‌دهید، تابع می‌تواند خودِ `book` را پر کند. بدون `&` فقط یک کپی می‌گیرد.

**۳. حرف اول بزرگ یعنی عمومی.** پکیج‌های JSON و GORM فقط فیلدهای عمومی را می‌بینند. فیلد `title` با حرف کوچک بی‌صدا نادیده گرفته می‌شود.

**۴. هر نوع یک مقدار صفر دارد.** متغیر مقداردهی‌نشده `None` نیست؛ عدد `0` است، رشته `""` و بولین `false`.

**۵. تگ‌ها متادیتای فیلد هستند.** متن داخل بک‌تیک جلوی فیلد، کار آرگومان‌های `CharField(max_length=200)` را می‌کند.

## راه‌اندازی پروژه

**Django**

</div>

```bash
pip install django djangorestframework django-filter
django-admin startproject bookshop
cd bookshop
python manage.py startapp books
```

<div dir="rtl">

**Gin**

</div>

```bash
mkdir bookshop && cd bookshop
go mod init bookshop
go get github.com/gin-gonic/gin gorm.io/gorm gorm.io/driver/sqlite
```

<div dir="rtl">

فایل `go.mod` همان `requirements.txt` است و `go.sum` هش پکیج‌ها را نگه می‌دارد. virtualenv لازم نیست.

اجرای همین ریپو (درایور SQLite به یک کامپایلر C نیاز دارد؛ روی مک `xcode-select --install`):

</div>

```bash
go run . createuser user123 securepassword
SECRET_KEY=change-me go run .
```

<div dir="rtl">

`INSTALLED_APPS` معادلی ندارد. اپ‌ها رجیستر نمی‌شوند و هر چیزی را که لازم دارید، در `main` می‌سازید و دستی پاس می‌دهید:

</div>

```go
// main.go

func main() {
	db, err := openDB("bookshop.db?_foreign_keys=on")
	if err != nil {
		log.Fatal(err)
	}

	// go run . createuser <username> <password>   (manage.py createsuperuser)
	if len(os.Args) == 4 && os.Args[1] == "createuser" {
		if _, err := createUser(db, os.Args[2], os.Args[3]); err != nil {
			log.Fatal(err)
		}
		log.Println("user created:", os.Args[2])
		return
	}

	secret := os.Getenv("SECRET_KEY")
	if secret == "" {
		log.Fatal("SECRET_KEY is not set")
	}
	log.Fatal(newRouter(db, []byte(secret)).Run("127.0.0.1:8000")) // manage.py runserver
}
```

<div dir="rtl">

ساختار فایل‌ها را عمداً شبیه جنگو نگه داشته‌ام:

| فایل | نقش در جنگو |
|---|---|
| `main.go` | `manage.py` و `settings.py` |
| `models.go` | `models.py` |
| `serializers.go` | `serializers.py` |
| `views.go` | `views.py` |
| `generics.go` | `rest_framework.viewsets` |
| `lists.go` | pagination و `django-filter` |
| `auth.go` | authentication و permissions |
| `urls.go` | `urls.py` |
| `api_test.go` | `tests.py` |

## مدل‌ها

**Django**

</div>

```python
from django.db import models

class Author(models.Model):
    name = models.CharField(max_length=100)
    birthdate = models.DateField()

    def __str__(self):
        return self.name

class Publisher(models.Model):
    name = models.CharField(max_length=100)
    location = models.CharField(max_length=100)

    def __str__(self):
        return self.name

class Book(models.Model):
    title = models.CharField(max_length=200)
    publication_date = models.DateField()
    author = models.ForeignKey(Author, on_delete=models.CASCADE)
    publisher = models.ForeignKey(Publisher, on_delete=models.CASCADE)

    def __str__(self):
        return self.title
```

<div dir="rtl">

**Gin + GORM**

</div>

```go
// models.go

// Author is models.Model: one struct = one table ("authors"), one field = one column.
type Author struct {
	ID        uint      `gorm:"primaryKey"`
	Name      string    `gorm:"size:100;not null"`
	Birthdate time.Time `gorm:"type:date;not null"`
}

type Publisher struct {
	ID       uint   `gorm:"primaryKey"`
	Name     string `gorm:"size:100;not null"`
	Location string `gorm:"size:100;not null"`
}

// Book has two foreign keys. Each one is two fields:
// AuthorID is the column (book.author_id), Author is the related object (book.author).
type Book struct {
	ID              uint      `gorm:"primaryKey"`
	Title           string    `gorm:"size:200;not null"`
	PublicationDate time.Time `gorm:"type:date;not null"`
	AuthorID        uint      `gorm:"not null;index"`
	Author          Author    `gorm:"constraint:OnDelete:CASCADE"`
	PublisherID     uint      `gorm:"not null;index"`
	Publisher       Publisher `gorm:"constraint:OnDelete:CASCADE"`
}

// String is __str__.
func (b Book) String() string { return b.Title }
```

<div dir="rtl">

فرق اصلی در کلید خارجی است. جنگو از روی `author` خودش `author_id` را می‌سازد، ولی اینجا هر دو را می‌نویسید: `AuthorID` ستون واقعی است و `Author` شیء مرتبط. تا وقتی `Preload` نزنید، `Author` خالی است. GORM برخلاف جنگو lazy load ندارد.

**مایگریشن**

</div>

```bash
python manage.py makemigrations
python manage.py migrate
```

```go
// main.go

// openDB is settings.DATABASES plus "manage.py migrate".
func openDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{TranslateError: true})
	if err != nil {
		return nil, err
	}
	return db, db.AutoMigrate(&Author{}, &Publisher{}, &Book{}, &User{}, &Token{})
}
```

<div dir="rtl">

`AutoMigrate` جدول و ستون جدید می‌سازد، ولی ستون حذف‌شده را پاک نمی‌کند و تاریخچه هم ندارد. برای یادگیری خوب است؛ در پروداکشن از [goose](https://github.com/pressly/goose) یا [golang-migrate](https://github.com/golang-migrate/migrate) استفاده کنید.

### کوئری‌ها

| Django ORM | GORM |
|---|---|
| `Book.objects.all()` | `db.Find(&books)` |
| `Book.objects.get(pk=1)` | `db.First(&book, 1)` |
| `.filter(author_id=1)` | `db.Where("author_id = ?", 1).Find(&books)` |
| `.exclude(author_id=1)` | `db.Not("author_id = ?", 1).Find(&books)` |
| `.order_by("-id")[:10]` | `db.Order("id DESC").Limit(10).Find(&books)` |
| `.count()` | `db.Model(&Book{}).Count(&n)` |
| `Book.objects.create(...)` | `db.Create(&book)` |
| `book.save()` | `db.Save(&book)` |
| `book.delete()` | `db.Delete(&book)` |
| `.prefetch_related("author")` | `db.Preload("Author").Find(&books)` |
| `.select_related("author")` | `db.Joins("Author").Find(&books)` |
| `get_or_create(...)` | `db.Where(...).FirstOrCreate(&obj)` |
| `transaction.atomic()` | `db.Transaction(func(tx *gorm.DB) error { ... })` |

داخل `Transaction` فقط از `tx` استفاده کنید. کوئری‌ای که با `db` بزنید بیرون از تراکنش اجرا می‌شود.

## سریالایزرها

در DRF یک کلاس هم ورودی را چک می‌کند و هم خروجی را می‌سازد. در Go این دو کار را به دو struct جدا می‌دهیم.

### سریالایزر پایه

**DRF**

</div>

```python
from rest_framework import serializers
from .models import Book, Author, Publisher

class BookSerializer(serializers.Serializer):
    id = serializers.IntegerField(read_only=True)
    title = serializers.CharField(max_length=200)
    publication_date = serializers.DateField()
    author = serializers.PrimaryKeyRelatedField(queryset=Author.objects.all())
    publisher = serializers.PrimaryKeyRelatedField(queryset=Publisher.objects.all())

    def create(self, validated_data):
        return Book.objects.create(**validated_data)

    def update(self, instance, validated_data):
        instance.title = validated_data.get('title', instance.title)
        instance.publication_date = validated_data.get('publication_date', instance.publication_date)
        instance.author = validated_data.get('author', instance.author)
        instance.publisher = validated_data.get('publisher', instance.publisher)
        instance.save()
        return instance
```

<div dir="rtl">

**Gin**

</div>

```go
// serializers.go

// BookInput is the write side of the serializer: what the client may send.
// There is no ID here, and that is what read_only=True means in Go.
type BookInput struct {
	Title           string `json:"title" binding:"required,min=5,max=200"`
	PublicationDate string `json:"publication_date" binding:"required,datetime=2006-01-02"`
	Author          uint   `json:"author" binding:"required"`
	Publisher       uint   `json:"publisher" binding:"required"`
}

// BookOutput is the read side: exactly the JSON the client gets back.
type BookOutput struct {
	ID              uint   `json:"id"`
	Title           string `json:"title"`
	PublicationDate string `json:"publication_date"`
	Author          uint   `json:"author"`
	Publisher       uint   `json:"publisher"`
}

// Apply copies validated input onto a model. It serves both create() and update().
func (in BookInput) Apply(b *Book) {
	b.Title = in.Title
	b.PublicationDate = parseDate(in.PublicationDate)
	b.AuthorID = in.Author
	b.PublisherID = in.Publisher
}

// NewBookOutput is to_representation(): model -> JSON shape.
func NewBookOutput(b Book) BookOutput {
	return BookOutput{
		ID:              b.ID,
		Title:           b.Title,
		PublicationDate: b.PublicationDate.Format(time.DateOnly),
		Author:          b.AuthorID,
		Publisher:       b.PublisherID,
	}
}
```

<div dir="rtl">

- `read_only=True` لازم نیست: `id` در `BookInput` نیست، پس کلاینت نمی‌تواند آن را بفرستد.
- رشته‌ی عجیب `2006-01-02` فرمت تاریخ در Go است. به‌جای `%Y-%m-%d`، همان تاریخِ نمونه‌ی ثابت را به شکلی که می‌خواهید می‌نویسید.
- `PrimaryKeyRelatedField` با یک کوئری چک می‌کند نویسنده وجود دارد. اینجا این کار را به foreign key دیتابیس می‌سپاریم و خطایش را به 400 تبدیل می‌کنیم ([مدیریت خطا](#مدیریت-خطا)).

خروجی هر دو یکی است:

</div>

```json
{
  "id": 1,
  "title": "Django Unleashed",
  "publication_date": "2021-05-15",
  "author": 1,
  "publisher": 2
}
```

<div dir="rtl">

معادل `many=True` یک حلقه است. یک بار با generics می‌نویسیم و برای همه‌ی مدل‌ها استفاده می‌کنیم:

</div>

```go
// serializers.go

// toOutputs is many=True. make(...) matters: a nil slice becomes null in JSON, not [].
func toOutputs[M, Out any](items []M, toOutput func(M) Out) []Out {
	out := make([]Out, 0, len(items))
	for _, item := range items {
		out = append(out, toOutput(item))
	}
	return out
}
```

<div dir="rtl">

### ModelSerializer

**DRF**

</div>

```python
class BookSerializer(serializers.ModelSerializer):
    class Meta:
        model = Book
        fields = ['id', 'title', 'publication_date', 'author', 'publisher']
```

<div dir="rtl">

**Gin**

معادل مستقیم ندارد. نزدیک‌ترین راه این است که تگ `json` را روی خود مدل بگذارید و مدل را برگردانید:

</div>

```go
type Publisher struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Name     string `gorm:"size:100" json:"name"`
	Location string `gorm:"size:100" json:"location"`
}

c.JSON(200, publisher)
```

<div dir="rtl">

کوتاه‌تر است، ولی شبیه `fields = "__all__"` عمل می‌کند: هر ستونی که فردا به مدل اضافه شود، به خروجی API هم می‌رود. برای همین در این پروژه struct خروجی جداست.

### سریالایزر تودرتو

**DRF**

</div>

```python
class AuthorSerializer(serializers.ModelSerializer):
    class Meta:
        model = Author
        fields = ['id', 'name', 'birthdate']

class PublisherSerializer(serializers.ModelSerializer):
    class Meta:
        model = Publisher
        fields = ['id', 'name', 'location']

class BookSerializer(serializers.ModelSerializer):
    author = AuthorSerializer(read_only=True)
    publisher = PublisherSerializer(read_only=True)

    class Meta:
        model = Book
        fields = ['id', 'title', 'publication_date', 'author', 'publisher']
```

<div dir="rtl">

**Gin**

</div>

```go
// serializers.go

type AuthorOutput struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Birthdate string `json:"birthdate"`
}

type PublisherOutput struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Location string `json:"location"`
}

// BookDetailOutput is the nested serializer: whole objects instead of IDs.
type BookDetailOutput struct {
	ID              uint            `json:"id"`
	Title           string          `json:"title"`
	PublicationDate string          `json:"publication_date"`
	Author          AuthorOutput    `json:"author"`
	Publisher       PublisherOutput `json:"publisher"`
}

func NewBookDetailOutput(b Book) BookDetailOutput {
	return BookDetailOutput{
		ID:              b.ID,
		Title:           b.Title,
		PublicationDate: b.PublicationDate.Format(time.DateOnly),
		Author:          NewAuthorOutput(b.Author),
		Publisher:       NewPublisherOutput(b.Publisher),
	}
}
```

<div dir="rtl">

ویو باید روابط را با `Preload` بگیرد:

</div>

```go
// views.go

// bookDetail returns the nested version of one book.
func bookDetail(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := pathID(c)
		if !ok {
			return
		}
		var book Book
		err := db.Preload("Author").Preload("Publisher").First(&book, id).Error
		if err != nil {
			fail(c, err)
			return
		}
		c.JSON(http.StatusOK, NewBookDetailOutput(book))
	}
}
```

<div dir="rtl">

اگر `Preload` را فراموش کنید، خطایی نمی‌گیرید. فقط نویسنده‌ای با `id: 0` و نام خالی برمی‌گردد. در جنگو همین فراموشی، مشکل N+1 می‌ساخت.

</div>

```json
{
  "id": 1,
  "title": "Django Unleashed",
  "publication_date": "2021-05-15",
  "author": {"id": 1, "name": "Andrew Smith", "birthdate": "1975-08-21"},
  "publisher": {"id": 2, "name": "Tech Publications", "location": "San Francisco"}
}
```

<div dir="rtl">

### اعتبارسنجی

**DRF**

</div>

```python
from datetime import date

class BookSerializer(serializers.ModelSerializer):
    class Meta:
        model = Book
        fields = ['id', 'title', 'publication_date', 'author', 'publisher']

    def validate_title(self, value):
        if len(value) < 5:
            raise serializers.ValidationError("Title must be at least 5 characters long.")
        return value

    def validate(self, data):
        if data['publication_date'] > date.today():
            raise serializers.ValidationError("Publication date cannot be in the future.")
        return data
```

<div dir="rtl">

**Gin**

قانون‌های تک‌فیلدی در تگ هستند و `validate_title` همان `min=5` است. قانونی که به کل شیء مربوط است، یک متد می‌شود:

</div>

```go
// serializers.go

// Validate is the serializer's validate(self, data): it runs after every field is valid.
func (in BookInput) Validate() error {
	// ISO dates sort alphabetically, so comparing strings is enough.
	if in.PublicationDate > time.Now().Format(time.DateOnly) {
		return errors.New("Publication date cannot be in the future.")
	}
	return nil
}
```

<div dir="rtl">

Gin متد `Validate` ما را نمی‌شناسد. تابع `bind` هر دو مرحله را اجرا می‌کند و نقش `is_valid()` را دارد:

</div>

```go
// serializers.go

// bind is serializer.is_valid(): parse JSON, check the tags, then call Validate() if there is one.
// On failure it has already written the 400, so the handler only has to return.
func bind(c *gin.Context, in any) bool {
	if err := c.ShouldBindJSON(in); err != nil {
		c.JSON(http.StatusBadRequest, bindErrors(err))
		return false
	}
	if v, ok := in.(interface{ Validate() error }); ok {
		if err := v.Validate(); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"non_field_errors": []string{err.Error()}})
			return false
		}
	}
	return true
}
```

<div dir="rtl">

خطای خام Gin برای کلاینت خوانا نیست، پس به شکل `serializer.errors` درش می‌آوریم:

</div>

```go
// serializers.go

// bindErrors is serializer.errors: {"title": ["..."]}.
func bindErrors(err error) gin.H {
	var fields validator.ValidationErrors
	if errors.As(err, &fields) {
		out := gin.H{}
		for _, f := range fields {
			out[f.Field()] = []string{message(f)}
		}
		return out
	}
	var wrongType *json.UnmarshalTypeError
	if errors.As(err, &wrongType) && wrongType.Field != "" {
		return gin.H{wrongType.Field: []string{"Incorrect type."}}
	}
	return gin.H{"detail": "JSON parse error."}
}

func message(f validator.FieldError) string {
	switch f.Tag() {
	case "required":
		return "This field is required."
	case "min":
		return fmt.Sprintf("Ensure this field has at least %s characters.", f.Param())
	case "max":
		return fmt.Sprintf("Ensure this field has no more than %s characters.", f.Param())
	case "datetime":
		return "Date has wrong format. Use YYYY-MM-DD."
	}
	return "Invalid value."
}
```

```json
{"title": ["Ensure this field has at least 5 characters."]}
```

<div dir="rtl">

خطای سطح شیء، مثل DRF، فقط وقتی می‌آید که همه‌ی فیلدها درست باشند:

</div>

```json
{"non_field_errors": ["Publication date cannot be in the future."]}
```

<div dir="rtl">

| DRF | تگ `binding` |
|---|---|
| `required=True` | `required` |
| `required=False` | `omitempty` |
| `max_length=200` / `min_length=5` | `max=200` / `min=5` |
| `min_value=1` (عدد) | `min=1` یا `gte=1` |
| `EmailField` | `email` |
| `URLField` | `url` |
| `UUIDField` | `uuid` |
| `ChoiceField(["a", "b"])` | `oneof=a b` |
| `ListField(child=CharField(min_length=2))` | `dive,min=2` |

## ویوها

### Function-Based Views

**DRF**

</div>

```python
from rest_framework.decorators import api_view
from rest_framework.response import Response
from rest_framework import status
from .models import Book
from .serializers import BookSerializer

@api_view(['GET', 'POST'])
def book_list(request):
    if request.method == 'GET':
        books = Book.objects.all()
        serializer = BookSerializer(books, many=True)
        return Response(serializer.data)
    elif request.method == 'POST':
        serializer = BookSerializer(data=request.data)
        if serializer.is_valid():
            serializer.save()
            return Response(serializer.data, status=status.HTTP_201_CREATED)
        return Response(serializer.errors, status=status.HTTP_400_BAD_REQUEST)
```

<div dir="rtl">

**Gin**

</div>

```go
// views.go

// listBooks takes its dependency (db) and returns the real handler.
func listBooks(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var books []Book
		if err := db.Order("id").Find(&books).Error; err != nil {
			fail(c, err)
			return
		}
		c.JSON(http.StatusOK, toOutputs(books, NewBookOutput))
	}
}

func createBook(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in BookInput
		if !bind(c, &in) {
			return
		}
		var book Book
		in.Apply(&book)
		if err := db.Create(&book).Error; err != nil {
			fail(c, err)
			return
		}
		c.JSON(http.StatusCreated, NewBookOutput(book))
	}
}
```

```go
// urls.go
api.GET("/fbv/books", listBooks(db))
api.POST("/fbv/books", createBook(db))
```

<div dir="rtl">

- `if request.method == ...` لازم نیست؛ هر متد HTTP روت خودش را دارد.
- جنگو اتصال دیتابیس را پشت صحنه و سراسری نگه می‌دارد. اینجا تابع بیرونی `db` را می‌گیرد و هندلر واقعی را برمی‌گرداند، مثل دکوریتوری که آرگومان دارد.
- `c.JSON` تابع را تمام نمی‌کند. بعد از پاسخ خطا حتماً `return` بنویسید.

### Class-Based Views

**DRF**

</div>

```python
from rest_framework.views import APIView
from rest_framework.response import Response
from rest_framework import status
from .models import Book
from .serializers import BookSerializer

class BookList(APIView):
    def get(self, request):
        books = Book.objects.all()
        serializer = BookSerializer(books, many=True)
        return Response(serializer.data)

    def post(self, request):
        serializer = BookSerializer(data=request.data)
        if serializer.is_valid():
            serializer.save()
            return Response(serializer.data, status=status.HTTP_201_CREATED)
        return Response(serializer.errors, status=status.HTTP_400_BAD_REQUEST)
```

<div dir="rtl">

**Gin**

</div>

```go
// views.go

// BookList is the APIView: dependencies are fields, HTTP methods are methods.
type BookList struct {
	DB *gorm.DB
}

func (h BookList) Get(c *gin.Context) {
	var books []Book
	if err := h.DB.WithContext(c.Request.Context()).Order("id").Find(&books).Error; err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, toOutputs(books, NewBookOutput))
}

func (h BookList) Post(c *gin.Context) {
	var in BookInput
	if !bind(c, &in) {
		return
	}
	var book Book
	in.Apply(&book)
	if err := h.DB.WithContext(c.Request.Context()).Create(&book).Error; err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, NewBookOutput(book))
}
```

```go
// urls.go
bookList := BookList{DB: db}
api.GET("/cbv/books", bookList.Get)
api.POST("/cbv/books", bookList.Post)
```

<div dir="rtl">

در پروژه‌های واقعی Gin این شکل را بیشتر می‌بینید: یک struct که وابستگی‌ها را نگه می‌دارد و متدهایی که هندلر هستند. `as_view()` لازم نیست. یک نمونه بین همه‌ی درخواست‌ها مشترک است، پس داده‌ی مخصوص یک درخواست را در فیلدهای struct نگذارید.

### مدیریت خطا

در DRF `Http404` را raise می‌کنید و exception handler پاسخ را می‌سازد. اینجا یک تابع همین کار را می‌کند:

</div>

```go
// views.go

// fail is DRF's exception handler: it turns a database error into a response.
func fail(c *gin.Context, err error) {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		c.JSON(http.StatusNotFound, gin.H{"detail": "Not found."})
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Related object does not exist."})
	default:
		c.Error(err) // gin.Logger prints it; the client never sees it
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Internal server error."})
	}
}
```

<div dir="rtl">

خطاهای `gorm.ErrForeignKeyViolated` و مشابهش فقط با `TranslateError: true` در `openDB` کار می‌کنند.

## Generic Views

**DRF**

</div>

```python
from rest_framework import generics
from .models import Book
from .serializers import BookSerializer

class BookListCreate(generics.ListCreateAPIView):
    queryset = Book.objects.all()
    serializer_class = BookSerializer

class BookDetail(generics.RetrieveUpdateDestroyAPIView):
    queryset = Book.objects.all()
    serializer_class = BookSerializer
```

<div dir="rtl">

**Gin**

Gin چنین چیزی ندارد، ولی با generics حدود صد خط کد می‌شود و آن‌وقت می‌بینید DRF پشت صحنه چه می‌کند. `M` مدل است، `In` ورودی و `Out` خروجی:

</div>

```go
// generics.go

// ModelViewSet is full CRUD for any model.
// M is the model, In the input struct, Out the output struct.
type ModelViewSet[M, In, Out any] struct {
	DB       *gorm.DB
	Apply    func(In, *M) // input -> model (create and update)
	ToInput  func(M) In   // model -> input (PATCH)
	ToOutput func(M) Out  // model -> JSON

	// Filter is optional, like filter_backends. It returns false after writing an error.
	Filter func(*gin.Context, *gorm.DB) (*gorm.DB, bool)
}

// query is get_queryset(). The context cancels the SQL if the client disconnects.
func (v ModelViewSet[M, In, Out]) query(c *gin.Context) *gorm.DB {
	return v.DB.WithContext(c.Request.Context())
}
```

<div dir="rtl">

`ListCreateAPIView`:

</div>

```go
// generics.go

func (v ModelViewSet[M, In, Out]) List(c *gin.Context) {
	q := v.query(c).Model(new(M)) // Book.objects.all(), not executed yet
	if v.Filter != nil {
		var ok bool
		if q, ok = v.Filter(c, q); !ok {
			return
		}
	}
	paginate(c, q, v.ToOutput)
}

func (v ModelViewSet[M, In, Out]) Create(c *gin.Context) {
	var in In
	if !bind(c, &in) {
		return
	}
	var obj M
	v.Apply(in, &obj)
	if err := v.query(c).Create(&obj).Error; err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, v.ToOutput(obj))
}
```

<div dir="rtl">

`RetrieveUpdateDestroyAPIView`:

</div>

```go
// generics.go

func (v ModelViewSet[M, In, Out]) Retrieve(c *gin.Context) {
	if obj, ok := v.getObject(c); ok {
		c.JSON(http.StatusOK, v.ToOutput(obj))
	}
}

// Update is PUT: start from an empty input, so every field is required again.
func (v ModelViewSet[M, In, Out]) Update(c *gin.Context) {
	if obj, ok := v.getObject(c); ok {
		var in In
		v.save(c, obj, in)
	}
}

// PartialUpdate is PATCH: start from the saved values. JSON only overwrites the keys it contains.
func (v ModelViewSet[M, In, Out]) PartialUpdate(c *gin.Context) {
	if obj, ok := v.getObject(c); ok {
		v.save(c, obj, v.ToInput(obj))
	}
}

func (v ModelViewSet[M, In, Out]) Destroy(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	res := v.query(c).Delete(new(M), id)
	if res.Error != nil {
		fail(c, res.Error)
		return
	}
	if res.RowsAffected == 0 {
		fail(c, gorm.ErrRecordNotFound)
		return
	}
	c.Status(http.StatusNoContent)
}

// getObject is get_object_or_404.
func (v ModelViewSet[M, In, Out]) getObject(c *gin.Context) (obj M, ok bool) {
	id, ok := pathID(c)
	if !ok {
		return obj, false
	}
	if err := v.query(c).First(&obj, id).Error; err != nil {
		fail(c, err)
		return obj, false
	}
	return obj, true
}

// save is the half that PUT and PATCH share.
func (v ModelViewSet[M, In, Out]) save(c *gin.Context, obj M, in In) {
	if !bind(c, &in) {
		return
	}
	v.Apply(in, &obj)
	if err := v.query(c).Save(&obj).Error; err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, v.ToOutput(obj))
}
```

<div dir="rtl">

فرق PUT و PATCH فقط نقطه‌ی شروع است. PATCH ورودی را اول با مقدارهای ذخیره‌شده پر می‌کند، و JSON فقط کلیدهایی را که فرستاده شده‌اند عوض می‌کند. این همان `partial=True` است.

| DRF | اینجا |
|---|---|
| `queryset` | پارامتر نوع `M` |
| `serializer_class` | `Apply`، `ToInput` و `ToOutput` |
| `get_queryset()` | متد `query` |
| `get_object()` | متد `getObject` |
| `filter_backends` | فیلد `Filter` |
| `pagination_class` | تابع `paginate` |

## ViewSet و Router

**DRF**

</div>

```python
from rest_framework import viewsets
from .models import Book
from .serializers import BookSerializer

class BookViewSet(viewsets.ModelViewSet):
    queryset = Book.objects.all()
    serializer_class = BookSerializer
```

```python
from rest_framework.routers import DefaultRouter
from .views import BookViewSet

router = DefaultRouter()
router.register(r'books', BookViewSet, basename='book')
```

```python
from django.contrib import admin
from django.urls import path, include

urlpatterns = [
    path('admin/', admin.site.urls),
    path('api/', include(router.urls)),
]
```

<div dir="rtl">

**Gin**

</div>

```go
// urls.go

func newBookViewSet(db *gorm.DB) ModelViewSet[Book, BookInput, BookOutput] {
	return ModelViewSet[Book, BookInput, BookOutput]{
		DB:       db,
		Apply:    BookInput.Apply,
		ToInput:  NewBookInput,
		ToOutput: NewBookOutput,
		Filter:   filterBooks,
	}
}
```

```go
// generics.go

// Register is router.register(): one call, six routes.
func (v ModelViewSet[M, In, Out]) Register(g *gin.RouterGroup, path string) {
	g.GET(path, v.List)
	g.POST(path, v.Create)
	g.GET(path+"/:id", v.Retrieve)
	g.PUT(path+"/:id", v.Update)
	g.PATCH(path+"/:id", v.PartialUpdate)
	g.DELETE(path+"/:id", v.Destroy)
}
```

<div dir="rtl">

عبارت `BookInput.Apply` خودِ متد را مثل یک تابع معمولی پاس می‌دهد، شبیه `Book.save` بدون پرانتز در پایتون.

همه‌ی URLها یک‌جا:

</div>

```go
// urls.go

// newRouter is urls.py. It takes its dependencies, so tests can pass their own database.
func newRouter(db *gorm.DB, secret []byte) *gin.Engine {
	useJSONNames()
	r := gin.Default() // gin.New() + Logger + Recovery middleware

	r.POST("/api/token-auth", obtainToken(db))
	r.POST("/api/token", obtainPair(db, secret))
	r.POST("/api/token/refresh", refreshAccess(secret))

	// Everything in this group goes through the permission middleware.
	api := r.Group("/api", IsAuthenticatedOrReadOnly(JWTAuth(secret), TokenAuth(db)))
	api.GET("", apiRoot)

	// 1. Function-based views
	api.GET("/fbv/books", listBooks(db))
	api.POST("/fbv/books", createBook(db))

	// 2. Class-based views
	bookList := BookList{DB: db}
	api.GET("/cbv/books", bookList.Get)
	api.POST("/cbv/books", bookList.Post)

	// 3. ViewSets
	newBookViewSet(db).Register(api, "/books")
	newAuthorViewSet(db).Register(api, "/authors")
	newPublisherViewSet(db).Register(api, "/publishers")

	// An extra route next to a viewset, like @action(detail=True)
	api.GET("/books/:id/detail", bookDetail(db))
	return r
}
```

<div dir="rtl">

- `DefaultRouter` آدرس را با اسلش آخر می‌سازد (`/api/books/`)، ولی روت‌های ما اسلش ندارند. Gin به آدرس بدون اسلش ریدایرکت می‌کند؛ بهتر است کلاینت از اول آدرس درست را بزند.
- `/books/:id/detail` معادل `@action(detail=True)` است.
- پنل ادمین و browsable API معادلی ندارند.

## Middleware

**Django**

</div>

```python
class TimingMiddleware:
    def __init__(self, get_response):
        self.get_response = get_response

    def __call__(self, request):
        start = time.monotonic()
        response = self.get_response(request)
        print(request.path, time.monotonic() - start)
        return response
```

<div dir="rtl">

**Gin**

</div>

```go
func Timing() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next() // self.get_response(request)
		fmt.Println(c.Request.URL.Path, time.Since(start))
	}
}

r.Use(Timing())                  // whole project, like settings.MIDDLEWARE
api := r.Group("/api", Timing()) // only this group
```

<div dir="rtl">

برای متوقف کردن درخواست از `c.AbortWithStatusJSON(...)` استفاده کنید. `return` تنها کافی نیست، چون Gin بعد از آن سراغ هندلر بعدی می‌رود.

## احراز هویت

اول کاربر و پسورد، که جنگو آماده داشت:

</div>

```go
// auth.go

// createUser is User.objects.create_user(): it never stores the raw password.
func createUser(db *gorm.DB, username, password string) (User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return User{}, err
	}
	user := User{Username: username, PasswordHash: string(hash)}
	return user, db.Create(&user).Error
}

// login is authenticate(username=..., password=...). On failure it has written the response.
func login(c *gin.Context, db *gorm.DB) (User, bool) {
	var in LoginInput
	if !bind(c, &in) {
		return User{}, false
	}
	var user User
	err := db.Where("username = ?", in.Username).First(&user).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, err)
		return User{}, false
	}
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)) != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"detail": "No active account found with the given credentials"})
		return User{}, false
	}
	return user, true
}
```

<div dir="rtl">

### توکن دیتابیسی

**DRF**

</div>

```python
INSTALLED_APPS = [
    ...
    'rest_framework.authtoken',
]
```

```python
REST_FRAMEWORK = {
    'DEFAULT_AUTHENTICATION_CLASSES': [
        'rest_framework.authentication.TokenAuthentication',
    ],
}
```

<div dir="rtl">

**Gin**

</div>

```go
// models.go

// Token is rest_framework.authtoken's Token.
type Token struct {
	Key    string `gorm:"primaryKey;size:40"`
	UserID uint   `gorm:"uniqueIndex;not null"`
	User   User   `gorm:"constraint:OnDelete:CASCADE"`
}
```

```go
// auth.go

// obtainToken is obtain_auth_token: Token.objects.get_or_create(user=user).
func obtainToken(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := login(c, db)
		if !ok {
			return
		}
		key := make([]byte, 20)
		rand.Read(key) // crypto/rand, never math/rand
		token := Token{UserID: user.ID}
		err := db.Where(Token{UserID: user.ID}).
			Attrs(Token{Key: hex.EncodeToString(key)}).
			FirstOrCreate(&token).Error
		if err != nil {
			fail(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"token": token.Key})
	}
}

// Authenticator is an authentication class: who is this request from?
type Authenticator func(c *gin.Context) (userID uint, ok bool)

// TokenAuth reads "Authorization: Token <key>" and looks the key up in the database.
func TokenAuth(db *gorm.DB) Authenticator {
	return func(c *gin.Context) (uint, bool) {
		key, found := strings.CutPrefix(c.GetHeader("Authorization"), "Token ")
		if !found {
			return 0, false
		}
		var token Token
		if err := db.Where("key = ?", key).First(&token).Error; err != nil {
			return 0, false
		}
		return token.UserID, true
	}
}
```

```bash
curl http://127.0.0.1:8000/api/token-auth -d '{"username":"user123","password":"securepassword"}'
curl -H "Authorization: Token your_token_here" http://127.0.0.1:8000/api/books
```

<div dir="rtl">

### JWT

**DRF**

</div>

```bash
pip install djangorestframework-simplejwt
```

```python
from datetime import timedelta

REST_FRAMEWORK = {
    'DEFAULT_AUTHENTICATION_CLASSES': [
        'rest_framework_simplejwt.authentication.JWTAuthentication',
    ],
}

SIMPLE_JWT = {
    'ACCESS_TOKEN_LIFETIME': timedelta(minutes=30),
    'REFRESH_TOKEN_LIFETIME': timedelta(days=1),
    'ROTATE_REFRESH_TOKENS': False,
    'ALGORITHM': 'HS256',
    'SIGNING_KEY': SECRET_KEY,
    'AUTH_HEADER_TYPES': ('Bearer',),
}
```

```python
from rest_framework_simplejwt.views import TokenObtainPairView, TokenRefreshView

urlpatterns = [
    # Your other URLs
    path('api/token/', TokenObtainPairView.as_view(), name='token_obtain_pair'),
    path('api/token/refresh/', TokenRefreshView.as_view(), name='token_refresh'),
]
```

<div dir="rtl">

**Gin**

</div>

```bash
go get github.com/golang-jwt/jwt/v5
```

```go
// auth.go

// Claims is the JWT payload. Type stops a refresh token being used as an access token.
type Claims struct {
	Type string `json:"token_type"`
	jwt.RegisteredClaims
}

func newJWT(secret []byte, userID uint, kind string, lifetime time.Duration) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		Type: kind,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatUint(uint64(userID), 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(lifetime)),
		},
	}).SignedString(secret)
}

func parseJWT(secret []byte, raw, kind string) (uint, error) {
	var claims Claims
	_, err := jwt.ParseWithClaims(raw, &claims,
		func(*jwt.Token) (any, error) { return secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), // never trust the token's own "alg"
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return 0, err
	}
	if claims.Type != kind {
		return 0, errors.New("wrong token type")
	}
	id, err := strconv.ParseUint(claims.Subject, 10, 63)
	return uint(id), err
}

// JWTAuth reads "Authorization: Bearer <token>". No database query is needed.
func JWTAuth(secret []byte) Authenticator {
	return func(c *gin.Context) (uint, bool) {
		raw, found := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !found {
			return 0, false
		}
		id, err := parseJWT(secret, raw, "access")
		return id, err == nil
	}
}
```

```go
// auth.go

// obtainPair is TokenObtainPairView.
func obtainPair(db *gorm.DB, secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := login(c, db)
		if !ok {
			return
		}
		access, err := newJWT(secret, user.ID, "access", accessLifetime)
		if err != nil {
			fail(c, err)
			return
		}
		refresh, err := newJWT(secret, user.ID, "refresh", refreshLifetime)
		if err != nil {
			fail(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"access": access, "refresh": refresh})
	}
}

// refreshAccess is TokenRefreshView.
func refreshAccess(secret []byte) gin.HandlerFunc {
	return func(c *gin.Context) {
		var in RefreshInput
		if !bind(c, &in) {
			return
		}
		userID, err := parseJWT(secret, in.Refresh, "refresh")
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"detail": "Token is invalid or expired"})
			return
		}
		access, err := newJWT(secret, userID, "access", accessLifetime)
		if err != nil {
			fail(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"access": access})
	}
}
```

<div dir="rtl">

سه چیزی که simplejwt خودش چک می‌کند و اینجا با شماست: الگوریتم امضا، تاریخ انقضا، و اینکه refresh token به‌جای access token استفاده نشود. هر سه در `parseJWT` هستند.

</div>

```bash
curl http://127.0.0.1:8000/api/token -d '{"username":"user123","password":"securepassword"}'
curl http://127.0.0.1:8000/api/token/refresh -d '{"refresh":"eyJhbGciOi..."}'
```

<div dir="rtl">

### Permission

`DEFAULT_AUTHENTICATION_CLASSES` فقط می‌گوید کاربر کیست و جلوی کسی را نمی‌گیرد. برای بستن API به permission نیاز دارید:

</div>

```python
REST_FRAMEWORK = {
    'DEFAULT_PERMISSION_CLASSES': [
        'rest_framework.permissions.IsAuthenticatedOrReadOnly',
    ],
}
```

<div dir="rtl">

در Gin هر دو در یک middleware جمع می‌شوند:

</div>

```go
// auth.go

// IsAuthenticatedOrReadOnly tries each authenticator in order; the first match wins.
func IsAuthenticatedOrReadOnly(auths ...Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		for _, auth := range auths {
			if id, ok := auth(c); ok {
				c.Set("userID", id) // request.user; read it with c.GetUint("userID")
				c.Next()
				return
			}
		}
		switch c.Request.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions: // SAFE_METHODS
			c.Next()
		default:
			c.AbortWithStatusJSON(http.StatusUnauthorized,
				gin.H{"detail": "Authentication credentials were not provided."})
		}
	}
}
```

```go
// urls.go
api := r.Group("/api", IsAuthenticatedOrReadOnly(JWTAuth(secret), TokenAuth(db)))
```

<div dir="rtl">

## صفحه‌بندی

**DRF**

</div>

```python
REST_FRAMEWORK = {
    'DEFAULT_PAGINATION_CLASS': 'rest_framework.pagination.PageNumberPagination',
    'PAGE_SIZE': 10
}
```

<div dir="rtl">

**Gin**

</div>

```go
// lists.go

// Page is the PageNumberPagination response. A nil *string becomes null.
type Page[T any] struct {
	Count    int64   `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []T     `json:"results"`
}

// paginate runs two queries, like DRF does: one COUNT and one LIMIT/OFFSET.
func paginate[M, Out any](c *gin.Context, q *gorm.DB, toOutput func(M) Out) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Invalid page."})
		return
	}

	q = q.Session(&gorm.Session{}) // makes q safe to use for two queries
	var count int64
	if err := q.Count(&count).Error; err != nil {
		fail(c, err)
		return
	}
	lastPage := max(1, (int(count)+pageSize-1)/pageSize)
	if page > lastPage {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Invalid page."})
		return
	}
	var items []M
	if err := q.Order("id").Limit(pageSize).Offset((page - 1) * pageSize).Find(&items).Error; err != nil {
		fail(c, err)
		return
	}

	out := Page[Out]{Count: count, Results: toOutputs(items, toOutput)}
	if page < lastPage {
		out.Next = pageURL(c, page+1)
	}
	if page > 1 {
		out.Previous = pageURL(c, page-1)
	}
	c.JSON(http.StatusOK, out)
}

// pageURL keeps the other query params, so ?author=1 survives page changes.
func pageURL(c *gin.Context, page int) *string {
	params := c.Request.URL.Query()
	params.Set("page", strconv.Itoa(page))
	url := baseURL(c) + c.Request.URL.Path + "?" + params.Encode()
	return &url
}
```

```json
{
  "count": 23,
  "next": "http://127.0.0.1:8000/api/books?page=2",
  "previous": null,
  "results": [
    {"id": 1, "title": "Django Unleashed", "publication_date": "2021-05-15", "author": 1, "publisher": 2}
  ]
}
```

<div dir="rtl">

## فیلتر

**DRF**

</div>

```python
from django_filters.rest_framework import DjangoFilterBackend
from rest_framework import generics
from .models import Book
from .serializers import BookSerializer

class BookListCreate(generics.ListCreateAPIView):
    queryset = Book.objects.all()
    serializer_class = BookSerializer
    filter_backends = [DjangoFilterBackend]
    filterset_fields = ['author', 'publisher']
```

<div dir="rtl">

**Gin**

</div>

```go
// lists.go

// BookFilter is the FilterSet. The form tag reads the query string.
type BookFilter struct {
	Author    uint `form:"author"`
	Publisher uint `form:"publisher"`
}

func filterBooks(c *gin.Context, q *gorm.DB) (*gorm.DB, bool) {
	var f BookFilter
	if err := c.ShouldBindQuery(&f); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"detail": "Filters must be numbers."})
		return nil, false
	}
	// Where with a struct skips zero values, so a missing filter adds no condition.
	return q.Where(&Book{AuthorID: f.Author, PublisherID: f.Publisher}), true
}
```

```bash
curl "http://127.0.0.1:8000/api/books?author=1&page=2"
```

<div dir="rtl">

این تابع به فیلد `Filter` در viewset داده می‌شود. کوئری GORM هم مثل QuerySet تنبل است: `Where` فقط شرط اضافه می‌کند و SQL با `Find`، `First` یا `Count` اجرا می‌شود.

## تست

**DRF**

</div>

```python
from rest_framework.test import APITestCase

class BookTests(APITestCase):
    def test_create_book(self):
        response = self.client.post('/api/books/', self.valid_book, format='json')
        self.assertEqual(response.status_code, 201)
        self.assertEqual(response.data['title'], 'Django Unleashed')
```

<div dir="rtl">

**Gin**

</div>

```go
// api_test.go

func TestCreateBook(t *testing.T) {
	cl := newClient(t)
	book := cl.do("POST", "/api/books", validBook, http.StatusCreated)
	if book["title"] != "Django Unleashed" {
		t.Errorf("title = %v", book["title"])
	}
}
```

<div dir="rtl">

`newClient` نقش `setUp` را دارد و برای هر تست یک دیتابیس تازه می‌سازد. `do` درخواست را با `httptest` مستقیم به روتر می‌دهد، بدون سرور واقعی. هر دو در [api_test.go](api_test.go) هستند.

</div>

```bash
go test ./...
```

<div dir="rtl">

## اشتباه‌های رایج جنگوکارها

**۱. `required` روی مقدار صفر.** این تگ یعنی «مقدار صفر نباشد». پس `0`، `false` و `""` رد می‌شوند، حتی اگر کلاینت واقعاً فرستاده باشدشان. اگر صفر مقدار معتبری است، فیلد را اشاره‌گر کنید:

</div>

```go
InStock *bool `json:"in_stock" binding:"required"` // false is accepted, missing is not
```

<div dir="rtl">

**۲. دادن رشته‌ی کاربر به `First`.** GORM رشته را به‌عنوان شرط SQL می‌خواند و این SQL injection است:

</div>

```go
db.First(&book, c.Param("id"))           // dangerous
db.First(&book, id)                      // safe: id is a number
db.First(&book, "id = ?", c.Param("id")) // safe: placeholder
```

<div dir="rtl">

**۳. `Updates` با struct.** فیلدهای صفر را نادیده می‌گیرد، پس نمی‌توانید با آن چیزی را خالی کنید. از `Save` یا map استفاده کنید:

</div>

```go
db.Model(&book).Updates(Book{Title: ""})             // does nothing to the title
db.Model(&book).Updates(map[string]any{"title": ""}) // title = ""
```

<div dir="rtl">

**۴. لیست خالی که `null` می‌شود.** خروجی `var out []BookOutput` در JSON می‌شود `null`. با `make([]BookOutput, 0)` می‌شود `[]`.

**۵. استفاده از `c` در goroutine.** Gin شیء Context را بعد از پاسخ دوباره مصرف می‌کند. مقدارهای لازم را قبلش بیرون بکشید یا `c.Copy()` بدهید. goroutine جای Celery را هم نمی‌گیرد: اگر برنامه بسته شود، کار نیمه‌تمام از بین می‌رود.

**۶. کلید خارجی در SQLite.** پیش‌فرض خاموش است. بدون `?_foreign_keys=on` نه `CASCADE` کار می‌کند و نه خطای نویسنده‌ی ناموجود.

## کی کدام را انتخاب کنیم

| نیاز | انتخاب |
|---|---|
| پنل ادمین، CRUD زیاد، تحویل سریع | Django و DRF |
| سرویس کوچک با درخواست همزمان زیاد | Gin |
| دیپلوی یک فایل باینری با مصرف حافظه‌ی کم | Gin |
| مدل داده‌ی پیچیده و مایگریشن‌های مداوم | Django |

تعداد خطوط Go بیشتر است، چون چیزی پنهان نیست. در عوض کامپایلر خیلی از اشتباه‌ها را قبل از اجرا می‌گیرد.

## منابع

- [مستندات Gin](https://gin-gonic.com/en/docs/)
- [مستندات GORM](https://gorm.io/docs/)
- [تگ‌های validator](https://pkg.go.dev/github.com/go-playground/validator/v10)
- [golang-jwt](https://github.com/golang-jwt/jwt)
- [A Tour of Go](https://go.dev/tour/)

</div>
