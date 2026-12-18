# Gin Cheat Sheet for Django Developers

English | [فارسی](Readme_fa.md)

[Web version with dark mode](https://mohsensalare.github.io/gin-cheat-sheet/#en) (source: [index.html](index.html)). After changing a README, rebuild it with `uv run web/build.py`.

This guide rebuilds the book shop API from [drf-cheat-sheet](https://github.com/mohsensalare/drf-cheat-sheet) in Gin. Each topic shows the Python code first, then the Go equivalent right below it.

The Go code comes from the files in this repo, so you can run the project, change it and test it. Imports are left out of the snippets to keep them short.

## Table of Contents

1. [Prerequisites](#prerequisites)
2. [Mental map](#mental-map)
3. [Five Go facts before you start](#five-go-facts-before-you-start)
4. [Setting up the project](#setting-up-the-project)
5. [Models](#models)
   - [Queries](#queries)
6. [Serializers](#serializers)
   - [Basic serializer](#basic-serializer)
   - [ModelSerializer](#modelserializer)
   - [Nested serializers](#nested-serializers)
   - [Validation](#validation)
7. [Views](#views)
   - [Function-based views](#function-based-views)
   - [Class-based views](#class-based-views)
   - [Error handling](#error-handling)
8. [Generic views](#generic-views)
9. [ViewSets and routers](#viewsets-and-routers)
10. [Middleware](#middleware)
11. [Authentication](#authentication)
    - [Database tokens](#database-tokens)
    - [JWT](#jwt)
    - [Permissions](#permissions)
12. [Pagination](#pagination)
13. [Filtering](#filtering)
14. [Tests](#tests)
15. [Common mistakes for Django developers](#common-mistakes-for-django-developers)
16. [Which one to choose](#which-one-to-choose)

## Prerequisites

This guide assumes you know Django and DRF, and are comfortable with HTTP and REST. You don't need to have written Go before, but you should know the topics below. They're all covered, with Python and Go examples, on a separate page: [Prerequisites: Go for Python developers](Prerequisites.md).

| Topic | Why you need it |
|---|---|
| [Values are copied](Prerequisites.md#a-variable-is-the-value) | `b := a` makes a new struct in Go |
| [Pointers](Prerequisites.md#pointers) | `bind(c, &in)` and `db.First(&book)` don't work without them |
| [Stack and heap](Prerequisites.md#stack-and-heap), [garbage collector](Prerequisites.md#garbage-collector) | when and how memory is freed |
| [defer](Prerequisites.md#closing-resources-with-defer) | replaces `with` and `finally` |
| [Numbers](Prerequisites.md#numbers) | integers overflow without an error |
| [Slices](Prerequisites.md#list-and-slice) | like a `list`, but slicing shares memory |
| [Maps](Prerequisites.md#dict-and-map) and [sets](Prerequisites.md#set-and-tuple) | unordered, and a missing key is not an error |
| [Strings](Prerequisites.md#strings) | `len` counts bytes, not letters |
| [Structs and interfaces](Prerequisites.md#classes-structs-and-interfaces) | replace classes and `Protocol` |
| [Goroutines](Prerequisites.md#goroutines-threads-and-asyncio) and [channels](Prerequisites.md#channels) | concurrency without `async` and `await` |
| [Races and locks](Prerequisites.md#races-and-locks) | all requests share one memory |
| [Context](Prerequisites.md#timeouts-and-cancellation) | timeouts and query cancellation |
| [Panics in goroutines](Prerequisites.md#errors-and-panics-in-goroutines) | one can bring down the whole server |

If you're short on time, read pointers, slices, maps and races first.

## Mental map

Django ships with everything. Gin is only a router, middleware, and JSON in and out. You pick the rest yourself; the ORM here is GORM.

| Django / DRF | Here |
|---|---|
| `models.Model` | a struct with GORM |
| `Serializer` for input | a struct with `binding` tags |
| `Serializer` for output | another struct with `json` tags |
| `request.data` and `is_valid()` | `c.ShouldBindJSON(&in)` |
| `request.query_params["page"]` | `c.Query("page")` |
| `kwargs["pk"]` | `c.Param("id")` |
| `request.headers` | `c.GetHeader("Authorization")` |
| `request.user` | `c.GetUint("userID")` (our middleware sets it) |
| `Response(data, status=201)` | `c.JSON(201, data)` |
| `urls.py` and `include()` | `r.Group("/api")` |
| `permission_classes` | middleware on a group |
| `ModelViewSet` | does not exist; we build it with generics |
| `settings.py` | environment variables and function arguments |
| `manage.py runserver` / Gunicorn | `go run .` / the compiled binary itself |

## Five Go facts before you start

**1. An error is a value.** Go has no `try/except`. A function returns the error and you check it right there.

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

**2. `&` means "the address of this variable".** Pass `&book` and the function can fill in `book` itself. Without `&` it only gets a copy.

**3. A capital first letter means public.** The JSON and GORM packages only see public fields. A lowercase `title` field is silently ignored.

**4. Every type has a zero value.** An unset variable is not `None`; a number is `0`, a string is `""`, a boolean is `false`.

**5. Tags are field metadata.** The backtick text after a field does the job of the arguments in `CharField(max_length=200)`.

## Setting up the project

**Django**

```bash
pip install django djangorestframework django-filter
django-admin startproject bookshop
cd bookshop
python manage.py startapp books
```

**Gin**

```bash
mkdir bookshop && cd bookshop
go mod init bookshop
go get github.com/gin-gonic/gin gorm.io/gorm gorm.io/driver/sqlite
```

`go.mod` is your `requirements.txt`, and `go.sum` stores package hashes. You don't need a virtualenv.

To run this repo (the SQLite driver needs a C compiler; on a Mac, `xcode-select --install`):

```bash
go run . createuser user123 securepassword
SECRET_KEY=change-me go run .
```

`INSTALLED_APPS` has no equivalent. Nothing gets registered: you create what you need in `main` and pass it along by hand.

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

The files are named to feel like Django:

| File | Role in Django |
|---|---|
| `main.go` | `manage.py` and `settings.py` |
| `models.go` | `models.py` |
| `serializers.go` | `serializers.py` |
| `views.go` | `views.py` |
| `generics.go` | `rest_framework.viewsets` |
| `lists.go` | pagination and `django-filter` |
| `auth.go` | authentication and permissions |
| `urls.go` | `urls.py` |
| `api_test.go` | `tests.py` |

## Models

**Django**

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

**Gin + GORM**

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

The main difference is the foreign key. Django derives `author_id` from `author`, but here you write both: `AuthorID` is the real column and `Author` is the related object. `Author` stays empty until you call `Preload`. Unlike Django, GORM has no lazy loading.

**Migrations**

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

`AutoMigrate` adds tables and columns, but it doesn't drop removed columns and keeps no history. That's fine for learning. In production use [goose](https://github.com/pressly/goose) or [golang-migrate](https://github.com/golang-migrate/migrate).

### Queries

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

Inside `Transaction`, use only `tx`. A query on `db` runs outside the transaction.

## Serializers

In DRF one class checks the input and builds the output. In Go, two separate structs do those two jobs.

### Basic serializer

**DRF**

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

**Gin**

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

- You don't need `read_only=True`: `BookInput` has no `id`, so the client can't send one.
- The odd string `2006-01-02` is Go's date format. Instead of `%Y-%m-%d`, you write that fixed reference date in the shape you want.
- `PrimaryKeyRelatedField` runs a query to check that the author exists. Here the database foreign key does that, and we turn its error into a 400 (see [Error handling](#error-handling)).

Both return the same output:

```json
{
  "id": 1,
  "title": "Django Unleashed",
  "publication_date": "2021-05-15",
  "author": 1,
  "publisher": 2
}
```

`many=True` is a loop. Write it once with generics and use it for every model:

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

### ModelSerializer

**DRF**

```python
class BookSerializer(serializers.ModelSerializer):
    class Meta:
        model = Book
        fields = ['id', 'title', 'publication_date', 'author', 'publisher']
```

**Gin**

There is no direct equivalent. The closest thing is to put `json` tags on the model and return the model itself:

```go
type Publisher struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Name     string `gorm:"size:100" json:"name"`
	Location string `gorm:"size:100" json:"location"`
}

c.JSON(200, publisher)
```

It's shorter, but it behaves like `fields = "__all__"`: any column you add tomorrow also shows up in the API. That's why this project keeps a separate output struct.

### Nested serializers

**DRF**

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

**Gin**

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

The view has to load the relations with `Preload`:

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

If you forget `Preload` you get no error, just an author with `id: 0` and an empty name. In Django the same slip gives you an N+1 problem.

```json
{
  "id": 1,
  "title": "Django Unleashed",
  "publication_date": "2021-05-15",
  "author": {"id": 1, "name": "Andrew Smith", "birthdate": "1975-08-21"},
  "publisher": {"id": 2, "name": "Tech Publications", "location": "San Francisco"}
}
```

### Validation

**DRF**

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

**Gin**

Single-field rules live in the tags, so `validate_title` is just `min=5`. A rule about the whole object becomes a method:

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

Gin doesn't know about our `Validate` method. The `bind` helper runs both steps and plays the role of `is_valid()`:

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

Gin's raw error isn't readable for clients, so we reshape it into `serializer.errors`:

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

As in DRF, the object-level error only appears once every field is valid:

```json
{"non_field_errors": ["Publication date cannot be in the future."]}
```

| DRF | `binding` tag |
|---|---|
| `required=True` | `required` |
| `required=False` | `omitempty` |
| `max_length=200` / `min_length=5` | `max=200` / `min=5` |
| `min_value=1` (number) | `min=1` or `gte=1` |
| `EmailField` | `email` |
| `URLField` | `url` |
| `UUIDField` | `uuid` |
| `ChoiceField(["a", "b"])` | `oneof=a b` |
| `ListField(child=CharField(min_length=2))` | `dive,min=2` |

## Views

### Function-based views

**DRF**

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

**Gin**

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

- You don't need `if request.method == ...`; each HTTP method has its own route.
- Django keeps the database connection global, behind the scenes. Here the outer function takes `db` and returns the real handler, like a decorator with arguments.
- `c.JSON` does not end the function. Always `return` after an error response.

### Class-based views

**DRF**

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

**Gin**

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

This is the shape you'll see most in real Gin projects: a struct that holds the dependencies, with methods as handlers. There is no `as_view()`. All requests share one instance, so never keep per-request data in the struct's fields.

### Error handling

In DRF you raise `Http404` and the exception handler builds the response. Here one function does that job:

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

Errors like `gorm.ErrForeignKeyViolated` only work with `TranslateError: true`, set in `openDB`.

## Generic views

**DRF**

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

**Gin**

Gin has nothing like this, but with generics it takes about a hundred lines, and you get to see what DRF does behind the scenes. `M` is the model, `In` the input and `Out` the output:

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

`ListCreateAPIView`:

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

`RetrieveUpdateDestroyAPIView`:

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

PUT and PATCH differ only in where they start. PATCH first fills the input with the saved values, and the JSON then overwrites only the keys it contains. That is `partial=True`.

| DRF | Here |
|---|---|
| `queryset` | the type parameter `M` |
| `serializer_class` | `Apply`, `ToInput` and `ToOutput` |
| `get_queryset()` | the `query` method |
| `get_object()` | the `getObject` method |
| `filter_backends` | the `Filter` field |
| `pagination_class` | the `paginate` function |

## ViewSets and routers

**DRF**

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

**Gin**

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

`BookInput.Apply` passes the method itself as a plain function, like `Book.save` without parentheses in Python.

All the URLs in one place:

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

- `DefaultRouter` builds URLs with a trailing slash (`/api/books/`), but our routes have none. Gin redirects to the version without it; clients should call the right URL in the first place.
- `/books/:id/detail` is the equivalent of `@action(detail=True)`.
- The admin panel and the browsable API have no equivalent.

## Middleware

**Django**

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

**Gin**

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

To stop a request, use `c.AbortWithStatusJSON(...)`. A plain `return` is not enough, because Gin then moves on to the next handler.

## Authentication

First, users and passwords, which Django gives you for free:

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

### Database tokens

**DRF**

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

**Gin**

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

### JWT

**DRF**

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

**Gin**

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

simplejwt checks three things for you that are your job here: the signing algorithm, the expiry date, and that a refresh token isn't used as an access token. All three are in `parseJWT`.

```bash
curl http://127.0.0.1:8000/api/token -d '{"username":"user123","password":"securepassword"}'
curl http://127.0.0.1:8000/api/token/refresh -d '{"refresh":"eyJhbGciOi..."}'
```

### Permissions

`DEFAULT_AUTHENTICATION_CLASSES` only says who the user is; it blocks nobody. To close the API you need a permission:

```python
REST_FRAMEWORK = {
    'DEFAULT_PERMISSION_CLASSES': [
        'rest_framework.permissions.IsAuthenticatedOrReadOnly',
    ],
}
```

In Gin, one middleware does both:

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

## Pagination

**DRF**

```python
REST_FRAMEWORK = {
    'DEFAULT_PAGINATION_CLASS': 'rest_framework.pagination.PageNumberPagination',
    'PAGE_SIZE': 10
}
```

**Gin**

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

## Filtering

**DRF**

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

**Gin**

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

This function goes into the viewset's `Filter` field. A GORM query is lazy like a QuerySet: `Where` only adds a condition, and the SQL runs on `Find`, `First` or `Count`.

## Tests

**DRF**

```python
from rest_framework.test import APITestCase

class BookTests(APITestCase):
    def test_create_book(self):
        response = self.client.post('/api/books/', self.valid_book, format='json')
        self.assertEqual(response.status_code, 201)
        self.assertEqual(response.data['title'], 'Django Unleashed')
```

**Gin**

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

`newClient` is `setUp`: it builds a fresh database for each test. `do` uses `httptest` to send the request straight into the router, with no real server. Both are in [api_test.go](api_test.go).

```bash
go test ./...
```

## Common mistakes for Django developers

**1. `required` on a zero value.** The tag means "not the zero value", so `0`, `false` and `""` are rejected even if the client really sent them. If zero is valid, make the field a pointer:

```go
InStock *bool `json:"in_stock" binding:"required"` // false is accepted, missing is not
```

**2. Passing a user's string to `First`.** GORM reads a string as a SQL condition, which is SQL injection:

```go
db.First(&book, c.Param("id"))           // dangerous
db.First(&book, id)                      // safe: id is a number
db.First(&book, "id = ?", c.Param("id")) // safe: placeholder
```

**3. `Updates` with a struct.** It skips zero-value fields, so you can't clear anything with it. Use `Save` or a map:

```go
db.Model(&book).Updates(Book{Title: ""})             // does nothing to the title
db.Model(&book).Updates(map[string]any{"title": ""}) // title = ""
```

**4. An empty list that becomes `null`.** `var out []BookOutput` turns into `null` in JSON. `make([]BookOutput, 0)` gives you `[]`.

**5. Using `c` in a goroutine.** Gin reuses the Context after the response. Copy out the values you need first, or pass `c.Copy()`. A goroutine doesn't replace Celery either: if the process stops, unfinished work is lost.

**6. Foreign keys in SQLite.** They are off by default. Without `?_foreign_keys=on` you get neither `CASCADE` nor an error for an unknown author.

## Which one to choose

| You need | Choose |
|---|---|
| An admin panel, lots of CRUD, fast delivery | Django and DRF |
| A small service with many concurrent requests | Gin |
| A single-binary deploy with low memory use | Gin |
| A complex data model with constant migrations | Django |

The Go version has more lines because nothing is hidden. In return, the compiler catches many mistakes before you run anything.

## Resources

- [Gin documentation](https://gin-gonic.com/en/docs/)
- [GORM documentation](https://gorm.io/docs/)
- [validator tags](https://pkg.go.dev/github.com/go-playground/validator/v10)
- [golang-jwt](https://github.com/golang-jwt/jwt)
- [A Tour of Go](https://go.dev/tour/)
