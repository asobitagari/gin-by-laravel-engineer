package validators_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/asobitagari/gin-by-laravel-engineer/internal/validators"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestCreateBookRequest_Valid(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(
		`{"title":"吾輩は猫である","authorId":1,"price":600}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.CreateBookRequest
	assert.NoError(t, c.ShouldBindJSON(&req))
}

func TestCreateBookRequest_MissingTitle(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(
		`{"authorId":1,"price":600}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.CreateBookRequest
	assert.Error(t, c.ShouldBindJSON(&req))
}

func TestCreateBookRequest_MissingAuthorId(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(
		`{"title":"吾輩は猫である","price":600}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.CreateBookRequest
	assert.Error(t, c.ShouldBindJSON(&req))
}

func TestUpdateBookRequest_Valid(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("PUT", "/", strings.NewReader(
		`{"title":"坊っちゃん","authorId":1,"price":700}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.UpdateBookRequest
	assert.NoError(t, c.ShouldBindJSON(&req))
}

func TestUpdateBookRequest_MissingTitle(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("PUT", "/", strings.NewReader(
		`{"authorId":1,"price":700}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.UpdateBookRequest
	assert.Error(t, c.ShouldBindJSON(&req))
}
