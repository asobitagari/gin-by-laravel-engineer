package validators_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/asobitagari/gin-by-laravel-engineer/internal/validators"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestUpdateUserRequest_Valid(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("PUT", "/", strings.NewReader(
		`{"name":"Test User","email":"test@example.com","isAdmin":false}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.UpdateUserRequest
	assert.NoError(t, c.ShouldBindJSON(&req))
}

func TestUpdateUserRequest_MissingName(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("PUT", "/", strings.NewReader(
		`{"email":"test@example.com","isAdmin":false}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.UpdateUserRequest
	assert.Error(t, c.ShouldBindJSON(&req))
}
