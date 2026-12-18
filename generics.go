package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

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

// Register is router.register(): one call, six routes.
func (v ModelViewSet[M, In, Out]) Register(g *gin.RouterGroup, path string) {
	g.GET(path, v.List)
	g.POST(path, v.Create)
	g.GET(path+"/:id", v.Retrieve)
	g.PUT(path+"/:id", v.Update)
	g.PATCH(path+"/:id", v.PartialUpdate)
	g.DELETE(path+"/:id", v.Destroy)
}

// pathID is <int:pk>. Gin only gives you strings, so you convert them yourself.
func pathID(c *gin.Context) (uint64, bool) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 63)
	if err != nil {
		fail(c, gorm.ErrRecordNotFound)
		return 0, false
	}
	return id, true
}
