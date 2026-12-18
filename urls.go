package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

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

func newBookViewSet(db *gorm.DB) ModelViewSet[Book, BookInput, BookOutput] {
	return ModelViewSet[Book, BookInput, BookOutput]{
		DB:       db,
		Apply:    BookInput.Apply,
		ToInput:  NewBookInput,
		ToOutput: NewBookOutput,
		Filter:   filterBooks,
	}
}

func newAuthorViewSet(db *gorm.DB) ModelViewSet[Author, AuthorInput, AuthorOutput] {
	return ModelViewSet[Author, AuthorInput, AuthorOutput]{
		DB: db, Apply: AuthorInput.Apply, ToInput: NewAuthorInput, ToOutput: NewAuthorOutput,
	}
}

func newPublisherViewSet(db *gorm.DB) ModelViewSet[Publisher, PublisherInput, PublisherOutput] {
	return ModelViewSet[Publisher, PublisherInput, PublisherOutput]{
		DB: db, Apply: PublisherInput.Apply, ToInput: NewPublisherInput, ToOutput: NewPublisherOutput,
	}
}

// apiRoot is DefaultRouter's root page.
func apiRoot(c *gin.Context) {
	base := baseURL(c) + "/api"
	c.JSON(http.StatusOK, gin.H{
		"books":      base + "/books",
		"authors":    base + "/authors",
		"publishers": base + "/publishers",
	})
}
