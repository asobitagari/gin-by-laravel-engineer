package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuth_Login_Success(t *testing.T) {
	r, database := newTestRouter(t)
	seedAdminUser(t, database)

	body, _ := json.Marshal(map[string]string{"email": "admin@example.com", "password": "password"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var res map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	assert.NotEmpty(t, res["accessToken"])
	assert.NotEmpty(t, res["refreshToken"])
}

func TestAuth_Login_InvalidCredentials(t *testing.T) {
	r, database := newTestRouter(t)
	seedAdminUser(t, database)

	body, _ := json.Marshal(map[string]string{"email": "admin@example.com", "password": "wrong"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuth_Register_Success(t *testing.T) {
	r, _ := newTestRouter(t)

	body, _ := json.Marshal(map[string]string{"name": "Test User", "email": "test@example.com", "password": "password1"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestAuth_Register_DuplicateEmail(t *testing.T) {
	r, database := newTestRouter(t)
	seedAdminUser(t, database)

	body, _ := json.Marshal(map[string]string{"name": "Another", "email": "admin@example.com", "password": "password1"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusConflict, w.Code)
}

func TestAuth_Logout_Success(t *testing.T) {
	r, database := newTestRouter(t)
	seedAdminUser(t, database)

	loginBody, _ := json.Marshal(map[string]string{"email": "admin@example.com", "password": "password"})
	loginW := httptest.NewRecorder()
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBuffer(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(loginW, loginReq)
	var loginRes map[string]string
	require.NoError(t, json.Unmarshal(loginW.Body.Bytes(), &loginRes))

	body, _ := json.Marshal(map[string]string{"token": loginRes["refreshToken"]})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/logout", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestAuth_RefreshToken_Success(t *testing.T) {
	r, database := newTestRouter(t)
	seedAdminUser(t, database)

	loginBody, _ := json.Marshal(map[string]string{"email": "admin@example.com", "password": "password"})
	loginW := httptest.NewRecorder()
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBuffer(loginBody))
	loginReq.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(loginW, loginReq)
	var loginRes map[string]string
	require.NoError(t, json.Unmarshal(loginW.Body.Bytes(), &loginRes))

	body, _ := json.Marshal(map[string]string{"refreshToken": loginRes["refreshToken"]})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/refresh-token", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var res map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	assert.NotEmpty(t, res["accessToken"])
}

func TestAuth_RefreshToken_Invalid(t *testing.T) {
	r, _ := newTestRouter(t)

	body, _ := json.Marshal(map[string]string{"refreshToken": "invalid-token"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/refresh-token", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}
