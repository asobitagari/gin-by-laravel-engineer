package middlewares_test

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

func createAuthorAsAdmin(t *testing.T, r http.Handler, token, name string) int {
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
	return int(res["ID"].(float64))
}

func TestAdminMiddleware_Admin(t *testing.T) {
	r, database := newTestRouter(t)
	seedAdminUser(t, database)
	token := loginAsAdmin(t, r)

	body, _ := json.Marshal(map[string]string{"name": "新しい著者"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/authors", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestAdminMiddleware_NonAdmin(t *testing.T) {
	r, database := newTestRouter(t)
	seedNonAdminUser(t, database)
	token := loginAs(t, r, "user@example.com", "password")

	body, _ := json.Marshal(map[string]string{"name": "新しい著者"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/authors", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestAdminMiddleware_CanDeleteAuthor(t *testing.T) {
	r, database := newTestRouter(t)
	seedAdminUser(t, database)
	token := loginAsAdmin(t, r)
	id := createAuthorAsAdmin(t, r, token, "削除対象")

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/authors/%d", id), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}
