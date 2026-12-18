package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const pageSize = 10 // PAGE_SIZE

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

// baseURL is the host part of request.build_absolute_uri().
func baseURL(c *gin.Context) string {
	if c.Request.TLS != nil {
		return "https://" + c.Request.Host
	}
	return "http://" + c.Request.Host
}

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
