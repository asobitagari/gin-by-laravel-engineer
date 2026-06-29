package validators_test

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/asobitagari/gin-by-laravel-engineer/internal/validators"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestUpdateProfileRequest_Valid(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("PUT", "/", strings.NewReader(
		`{"name":"新しい名前"}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.UpdateProfileRequest
	assert.NoError(t, c.ShouldBindJSON(&req))
}

func TestUpdateProfileRequest_MissingName(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("PUT", "/", strings.NewReader(`{}`))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.UpdateProfileRequest
	assert.Error(t, c.ShouldBindJSON(&req))
}

func TestUpdatePasswordRequest_Valid(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("PUT", "/", strings.NewReader(
		`{"currentPassword":"oldpass1","newPassword":"newpass123"}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.UpdatePasswordRequest
	assert.NoError(t, c.ShouldBindJSON(&req))
}

func TestUpdatePasswordRequest_MissingCurrentPassword(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("PUT", "/", strings.NewReader(
		`{"newPassword":"newpass123"}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.UpdatePasswordRequest
	assert.Error(t, c.ShouldBindJSON(&req))
}

func TestUpdatePasswordRequest_ShortNewPassword(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("PUT", "/", strings.NewReader(
		`{"currentPassword":"oldpass1","newPassword":"short"}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.UpdatePasswordRequest
	assert.Error(t, c.ShouldBindJSON(&req))
}
