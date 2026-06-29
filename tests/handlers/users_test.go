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

func seedUser(t *testing.T, database *gorm.DB, name, email string, isAdmin bool) uint {
	t.Helper()
	hashed, err := shared.HashPassword("password")
	require.NoError(t, err)
	user := db.UserModel{Name: name, Email: email, Password: hashed, IsAdmin: isAdmin}
	require.NoError(t, database.FirstOrCreate(&user, db.UserModel{Email: email}).Error)
	return user.ID
}

func TestUsers_Index(t *testing.T) {
	r, _ := newTestRouter(t)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestUsers_Show(t *testing.T) {
	r, database := newTestRouter(t)
	id := seedUser(t, database, "Test User", "testuser@example.com", false)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/users/%d", id), nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestUsers_Show_NotFound(t *testing.T) {
	r, _ := newTestRouter(t)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/users/9999", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestUsers_Update_AsAdmin(t *testing.T) {
	r, database := newTestRouter(t)
	seedAdminUser(t, database)
	token := loginAsAdmin(t, r)
	id := seedUser(t, database, "Target", "target@example.com", false)

	body, _ := json.Marshal(map[string]any{"name": "Updated", "email": "updated@example.com", "isAdmin": false})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/users/%d", id), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestUsers_Delete_AsAdmin(t *testing.T) {
	r, database := newTestRouter(t)
	seedAdminUser(t, database)
	token := loginAsAdmin(t, r)
	id := seedUser(t, database, "ToDelete", "todelete@example.com", false)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/users/%d", id), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestUsers_Delete_Forbidden(t *testing.T) {
	r, database := newTestRouter(t)
	seedNonAdminUser(t, database)
	targetID := seedUser(t, database, "Target", "target2@example.com", false)
	token := loginAs(t, r, "user@example.com", "password")

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/users/%d", targetID), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}
