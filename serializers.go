package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// ---- Book ----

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

// NewBookInput turns a saved book back into input. PATCH starts from this.
func NewBookInput(b Book) BookInput {
	return BookInput{
		Title:           b.Title,
		PublicationDate: b.PublicationDate.Format(time.DateOnly),
		Author:          b.AuthorID,
		Publisher:       b.PublisherID,
	}
}

// Validate is the serializer's validate(self, data): it runs after every field is valid.
func (in BookInput) Validate() error {
	// ISO dates sort alphabetically, so comparing strings is enough.
	if in.PublicationDate > time.Now().Format(time.DateOnly) {
		return errors.New("Publication date cannot be in the future.")
	}
	return nil
}

// ---- Nested ----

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

// ---- Author ----

type AuthorInput struct {
	Name      string `json:"name" binding:"required,max=100"`
	Birthdate string `json:"birthdate" binding:"required,datetime=2006-01-02"`
}

type AuthorOutput struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Birthdate string `json:"birthdate"`
}

func (in AuthorInput) Apply(a *Author) {
	a.Name = in.Name
	a.Birthdate = parseDate(in.Birthdate)
}

func NewAuthorOutput(a Author) AuthorOutput {
	return AuthorOutput{ID: a.ID, Name: a.Name, Birthdate: a.Birthdate.Format(time.DateOnly)}
}

func NewAuthorInput(a Author) AuthorInput {
	return AuthorInput{Name: a.Name, Birthdate: a.Birthdate.Format(time.DateOnly)}
}

// ---- Publisher ----

type PublisherInput struct {
	Name     string `json:"name" binding:"required,max=100"`
	Location string `json:"location" binding:"required,max=100"`
}

type PublisherOutput struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Location string `json:"location"`
}

func (in PublisherInput) Apply(p *Publisher) {
	p.Name = in.Name
	p.Location = in.Location
}

func NewPublisherOutput(p Publisher) PublisherOutput {
	return PublisherOutput{ID: p.ID, Name: p.Name, Location: p.Location}
}

func NewPublisherInput(p Publisher) PublisherInput {
	return PublisherInput{Name: p.Name, Location: p.Location}
}

// ---- Shared helpers ----

// parseDate ignores the error because the datetime tag has already checked the format.
func parseDate(s string) time.Time {
	t, _ := time.Parse(time.DateOnly, s)
	return t
}

// toOutputs is many=True. make(...) matters: a nil slice becomes null in JSON, not [].
func toOutputs[M, Out any](items []M, toOutput func(M) Out) []Out {
	out := make([]Out, 0, len(items))
	for _, item := range items {
		out = append(out, toOutput(item))
	}
	return out
}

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

// useJSONNames makes validation errors say "publication_date" instead of "PublicationDate".
func useJSONNames() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(func(f reflect.StructField) string {
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			return name
		})
	}
}
