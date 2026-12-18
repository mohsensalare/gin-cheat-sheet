package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

var testSecret = []byte("test-secret-that-is-32-bytes-long")

// client is APIClient: it sends requests straight into the router, no server needed.
type client struct {
	t      *testing.T
	router *gin.Engine
	auth   string
}

func (cl client) do(method, path, body string, wantStatus int) map[string]any {
	cl.t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", cl.auth)
	rec := httptest.NewRecorder()
	cl.router.ServeHTTP(rec, req)

	if rec.Code != wantStatus {
		cl.t.Fatalf("%s %s: got %d, want %d: %s", method, path, rec.Code, wantStatus, rec.Body)
	}
	var out map[string]any
	json.Unmarshal(rec.Body.Bytes(), &out) // stays nil for 204 and for lists
	return out
}

// newClient is setUp(): a fresh database file, one user, one author and one publisher.
func newClient(t *testing.T) client {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := openDB(filepath.Join(t.TempDir(), "test.db") + "?_foreign_keys=on")
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	t.Cleanup(func() { sqlDB.Close() })

	user, err := createUser(db, "user123", "securepassword")
	if err != nil {
		t.Fatal(err)
	}
	access, _ := newJWT(testSecret, user.ID, "access", time.Minute)
	cl := client{t: t, router: newRouter(db, testSecret), auth: "Bearer " + access}
	cl.do("POST", "/api/authors", `{"name":"Andrew Smith","birthdate":"1975-08-21"}`, 201)
	cl.do("POST", "/api/publishers", `{"name":"Tech Publications","location":"San Francisco"}`, 201)
	return cl
}

const validBook = `{"title":"Django Unleashed","publication_date":"2021-05-15","author":1,"publisher":1}`

func TestCreateBook(t *testing.T) {
	cl := newClient(t)
	book := cl.do("POST", "/api/books", validBook, http.StatusCreated)
	if book["title"] != "Django Unleashed" {
		t.Errorf("title = %v", book["title"])
	}
}

func TestThreeStylesAgree(t *testing.T) {
	cl := newClient(t)
	for i, path := range []string{"/api/fbv/books", "/api/cbv/books", "/api/books"} {
		book := cl.do("POST", path, validBook, 201)
		want := fmt.Sprintf("map[author:1 id:%d publication_date:2021-05-15 publisher:1 title:Django Unleashed]", i+1)
		if got := fmt.Sprint(book); got != want {
			t.Errorf("%s: got %s, want %s", path, got, want)
		}
		cl.do("GET", path, "", 200)
	}
}

// Table-driven test: Go's version of pytest.mark.parametrize.
func TestValidation(t *testing.T) {
	cl := newClient(t)
	tests := []struct {
		name, body, want string
	}{
		{"short title", `{"title":"Go","publication_date":"2021-05-15","author":1,"publisher":1}`,
			"map[title:[Ensure this field has at least 5 characters.]]"},
		{"missing field", `{"title":"Django Unleashed","author":1,"publisher":1}`,
			"map[publication_date:[This field is required.]]"},
		{"bad date", `{"title":"Django Unleashed","publication_date":"15/05/2021","author":1,"publisher":1}`,
			"map[publication_date:[Date has wrong format. Use YYYY-MM-DD.]]"},
		{"future date", `{"title":"Django Unleashed","publication_date":"2999-01-01","author":1,"publisher":1}`,
			"map[non_field_errors:[Publication date cannot be in the future.]]"},
		{"wrong type", `{"title":"Django Unleashed","publication_date":"2021-05-15","author":"x","publisher":1}`,
			"map[author:[Incorrect type.]]"},
		{"unknown author", `{"title":"Django Unleashed","publication_date":"2021-05-15","author":99,"publisher":1}`,
			"map[detail:Related object does not exist.]"},
		{"broken JSON", `{"title":`, "map[detail:JSON parse error.]"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cl.t = t
			if got := fmt.Sprint(cl.do("POST", "/api/books", tt.body, 400)); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestUpdateAndDelete(t *testing.T) {
	cl := newClient(t)
	cl.do("POST", "/api/books", validBook, 201)

	// PATCH keeps what you leave out, PUT asks for everything.
	book := cl.do("PATCH", "/api/books/1", `{"title":"New title"}`, 200)
	if book["title"] != "New title" || book["publication_date"] != "2021-05-15" {
		t.Errorf("PATCH result: %v", book)
	}
	cl.do("PATCH", "/api/books/1", `{"title":""}`, 400)
	cl.do("PUT", "/api/books/1", `{"title":"New title"}`, 400)
	cl.do("PUT", "/api/books/1", validBook, 200)

	detail := cl.do("GET", "/api/books/1/detail", "", 200)
	if name := detail["author"].(map[string]any)["name"]; name != "Andrew Smith" {
		t.Errorf("nested author = %v", name)
	}

	// on_delete=CASCADE: deleting the author deletes the book.
	cl.do("DELETE", "/api/authors/1", "", 204)
	cl.do("GET", "/api/books/1", "", 404)
	cl.do("DELETE", "/api/books/1", "", 404)
	cl.do("GET", "/api/books/abc", "", 404)
}

func TestPaginationAndFilter(t *testing.T) {
	cl := newClient(t)
	empty := cl.do("GET", "/api/books", "", 200)
	if results, ok := empty["results"].([]any); !ok || len(results) != 0 {
		t.Errorf("empty list must be [], got %v", empty["results"])
	}

	cl.do("POST", "/api/authors", `{"name":"Second","birthdate":"1980-01-01"}`, 201)
	for range 12 {
		cl.do("POST", "/api/books", validBook, 201)
	}
	cl.do("POST", "/api/books", strings.Replace(validBook, `"author":1`, `"author":2`, 1), 201)

	first := cl.do("GET", "/api/books", "", 200)
	if first["count"] != 13.0 || len(first["results"].([]any)) != 10 || first["previous"] != nil {
		t.Errorf("page 1: %v", first)
	}
	filtered := cl.do("GET", "/api/books?author=1", "", 200)
	if filtered["count"] != 12.0 || filtered["next"] != "http://example.com/api/books?author=1&page=2" {
		t.Errorf("filtered: count=%v next=%v", filtered["count"], filtered["next"])
	}
	second := cl.do("GET", "/api/books?author=1&page=2", "", 200)
	if len(second["results"].([]any)) != 2 || second["next"] != nil {
		t.Errorf("page 2: %v", second)
	}
	cl.do("GET", "/api/books?page=9", "", 404)
	cl.do("GET", "/api/books?page=x", "", 404)
	cl.do("GET", "/api/books?author=x", "", 400)
}

func TestAuth(t *testing.T) {
	cl := newClient(t)
	const creds = `{"username":"user123","password":"securepassword"}`

	cl.auth = ""
	cl.do("GET", "/api/books", "", 200)
	cl.do("POST", "/api/books", validBook, 401)
	cl.do("POST", "/api/token", `{"username":"user123","password":"wrong"}`, 401)
	cl.do("POST", "/api/token", `{"username":"nobody","password":"wrong"}`, 401)

	// JWT
	pair := cl.do("POST", "/api/token", creds, 200)
	cl.auth = "Bearer " + pair["refresh"].(string)
	cl.do("POST", "/api/books", validBook, 401) // a refresh token is not an access token
	fresh := cl.do("POST", "/api/token/refresh", fmt.Sprintf(`{"refresh":%q}`, pair["refresh"]), 200)
	cl.do("POST", "/api/token/refresh", fmt.Sprintf(`{"refresh":%q}`, pair["access"]), 401)
	cl.auth = "Bearer " + fresh["access"].(string)
	cl.do("POST", "/api/books", validBook, 201)

	expired, _ := newJWT(testSecret, 1, "access", -time.Minute)
	cl.auth = "Bearer " + expired
	cl.do("POST", "/api/books", validBook, 401)

	// Database token: asking twice returns the same key
	token := cl.do("POST", "/api/token-auth", creds, 200)["token"]
	if again := cl.do("POST", "/api/token-auth", creds, 200)["token"]; again != token {
		t.Errorf("token changed: %v -> %v", token, again)
	}
	cl.auth = fmt.Sprintf("Token %v", token)
	cl.do("POST", "/api/books", validBook, 201)
	cl.auth = "Token wrong"
	cl.do("POST", "/api/books", validBook, 401)
}
