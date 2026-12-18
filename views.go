package main

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ---- Function-based views ----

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

// ---- Class-based views ----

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
