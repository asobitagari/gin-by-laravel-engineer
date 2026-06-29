package validators_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/asobitagari/gin-by-laravel-engineer/internal/validators"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestCreateAuthorRequest_Valid(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(
		`{"name":"夏目漱石"}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.CreateAuthorRequest
	assert.NoError(t, c.ShouldBindJSON(&req))
}

func TestCreateAuthorRequest_MissingName(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(`{}`))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.CreateAuthorRequest
	assert.Error(t, c.ShouldBindJSON(&req))
}

func TestCreateAuthorRequest_WithEmail(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(
		`{"name":"夏目漱石","email":"soseki@example.com"}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.CreateAuthorRequest
	assert.NoError(t, c.ShouldBindJSON(&req))
}

func TestUpdateAuthorRequest_Valid(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("PUT", "/", strings.NewReader(
		`{"name":"夏目漱石（更新）"}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.UpdateAuthorRequest
	assert.NoError(t, c.ShouldBindJSON(&req))
}

func TestUpdateAuthorRequest_MissingName(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("PUT", "/", strings.NewReader(`{}`))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.UpdateAuthorRequest
	assert.Error(t, c.ShouldBindJSON(&req))
}
