package handlers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/asobitagari/gin-by-laravel-engineer/internal/db"
	"github.com/asobitagari/gin-by-laravel-engineer/internal/shared"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func seedNonAdminUser(t *testing.T, database *gorm.DB) {
	t.Helper()
	hashed, err := shared.HashPassword("password")
	require.NoError(t, err)
	user := db.UserModel{Name: "User", Email: "user@example.com", Password: hashed, IsAdmin: false}
	require.NoError(t, database.FirstOrCreate(&user, db.UserModel{Email: user.Email}).Error)
}

func loginAs(t *testing.T, r http.Handler, email, password string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"email": email, "password": password})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var res map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	return res["accessToken"]
}

func createAuthor(t *testing.T, r http.Handler, token, name string) map[string]any {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"name": name})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/authors", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)
	var res map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	return res
}

func authorID(t *testing.T, author map[string]any) int {
	t.Helper()
	id, ok := author["ID"].(float64)
	require.True(t, ok, "author ID not found in response: %v", author)
	return int(id)
}

func TestAuthors_Index(t *testing.T) {
	r, _ := newTestRouter(t)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/authors", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAuthors_Show(t *testing.T) {
	r, database := newTestRouter(t)
	seedAdminUser(t, database)
	token := loginAsAdmin(t, r)
	author := createAuthor(t, r, token, "夏目漱石")
	id := authorID(t, author)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/authors/%d", id), nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAuthors_Show_NotFound(t *testing.T) {
	r, _ := newTestRouter(t)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/authors/9999", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestAuthors_Create_AsAdmin(t *testing.T) {
	r, database := newTestRouter(t)
	seedAdminUser(t, database)
	token := loginAsAdmin(t, r)

	body, _ := json.Marshal(map[string]string{"name": "太宰治"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/authors", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestAuthors_Create_Unauthorized(t *testing.T) {
	r, _ := newTestRouter(t)

	body, _ := json.Marshal(map[string]string{"name": "太宰治"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/authors", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthors_Create_Forbidden(t *testing.T) {
	r, database := newTestRouter(t)
	seedNonAdminUser(t, database)
	token := loginAs(t, r, "user@example.com", "password")

	body, _ := json.Marshal(map[string]string{"name": "太宰治"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/authors", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestAuthors_Update_AsAdmin(t *testing.T) {
	r, database := newTestRouter(t)
	seedAdminUser(t, database)
	token := loginAsAdmin(t, r)
	author := createAuthor(t, r, token, "夏目漱石")
	id := authorID(t, author)

	body, _ := json.Marshal(map[string]string{"name": "夏目漱石（更新）"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/authors/%d", id), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestAuthors_Delete_AsAdmin(t *testing.T) {
	r, database := newTestRouter(t)
	seedAdminUser(t, database)
	token := loginAsAdmin(t, r)
	author := createAuthor(t, r, token, "削除対象")
	id := authorID(t, author)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/authors/%d", id), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}
