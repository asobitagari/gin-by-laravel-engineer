package validators_test

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/asobitagari/gin-by-laravel-engineer/internal/validators"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	os.Exit(m.Run())
}

func TestLoginRequest_Valid(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(
		`{"email":"test@example.com","password":"password"}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.LoginRequest
	assert.NoError(t, c.ShouldBindJSON(&req))
}

func TestLoginRequest_MissingPassword(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(
		`{"email":"test@example.com"}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.LoginRequest
	assert.Error(t, c.ShouldBindJSON(&req))
}

func TestLoginRequest_InvalidEmail(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(
		`{"email":"not-an-email","password":"password"}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.LoginRequest
	assert.Error(t, c.ShouldBindJSON(&req))
}

func TestRegisterRequest_Valid(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(
		`{"name":"Test User","email":"test@example.com","password":"password1"}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.RegisterRequest
	assert.NoError(t, c.ShouldBindJSON(&req))
}

func TestRegisterRequest_MissingName(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(
		`{"email":"test@example.com","password":"password1"}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.RegisterRequest
	assert.Error(t, c.ShouldBindJSON(&req))
}

func TestLogoutRequest_Valid(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(
		`{"token":"some-refresh-token"}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.LogoutRequest
	assert.NoError(t, c.ShouldBindJSON(&req))
}

func TestLogoutRequest_MissingToken(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(`{}`))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.LogoutRequest
	assert.Error(t, c.ShouldBindJSON(&req))
}

func TestRefreshTokenRequest_Valid(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(
		`{"refreshToken":"some-token"}`,
	))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.RefreshTokenRequest
	assert.NoError(t, c.ShouldBindJSON(&req))
}

func TestRefreshTokenRequest_Missing(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(`{}`))
	c.Request.Header.Set("Content-Type", "application/json")

	var req validators.RefreshTokenRequest
	assert.Error(t, c.ShouldBindJSON(&req))
}
