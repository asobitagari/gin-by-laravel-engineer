package handlers_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func createBook(t *testing.T, r http.Handler, token, title string, authorID, price int) map[string]any {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"title": title, "authorId": authorID, "price": price})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/books", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)
	var res map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	return res
}

func bookID(t *testing.T, book map[string]any) int {
	t.Helper()
	id, ok := book["ID"].(float64)
	require.True(t, ok, "book ID not found in response: %v", book)
	return int(id)
}

func TestBooks_Index(t *testing.T) {
	r, _ := newTestRouter(t)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/books", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestBooks_Show(t *testing.T) {
	r, database := newTestRouter(t)
	seedAdminUser(t, database)
	token := loginAsAdmin(t, r)
	author := createAuthor(t, r, token, "夏目漱石")
	aID := authorID(t, author)
	book := createBook(t, r, token, "吾輩は猫である", aID, 600)
	id := bookID(t, book)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/books/%d", id), nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestBooks_Show_NotFound(t *testing.T) {
	r, _ := newTestRouter(t)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/books/9999", nil)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestBooks_Create_AsAdmin(t *testing.T) {
	r, database := newTestRouter(t)
	seedAdminUser(t, database)
	token := loginAsAdmin(t, r)
	author := createAuthor(t, r, token, "芥川龍之介")
	aID := authorID(t, author)

	body, _ := json.Marshal(map[string]any{"title": "羅生門", "authorId": aID, "price": 500})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/books", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestBooks_Create_Unauthorized(t *testing.T) {
	r, _ := newTestRouter(t)

	body, _ := json.Marshal(map[string]any{"title": "羅生門", "authorId": 1, "price": 500})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/books", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestBooks_Create_ValidationError(t *testing.T) {
	r, database := newTestRouter(t)
	seedAdminUser(t, database)
	token := loginAsAdmin(t, r)

	body, _ := json.Marshal(map[string]any{"title": "タイトルのみ"})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/books", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
}

func TestBooks_Update_AsAdmin(t *testing.T) {
	r, database := newTestRouter(t)
	seedAdminUser(t, database)
	token := loginAsAdmin(t, r)
	author := createAuthor(t, r, token, "夏目漱石")
	aID := authorID(t, author)
	book := createBook(t, r, token, "吾輩は猫である", aID, 600)
	id := bookID(t, book)

	body, _ := json.Marshal(map[string]any{"title": "坊っちゃん", "authorId": aID, "price": 700})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, fmt.Sprintf("/api/books/%d", id), bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestBooks_Delete_AsAdmin(t *testing.T) {
	r, database := newTestRouter(t)
	seedAdminUser(t, database)
	token := loginAsAdmin(t, r)
	author := createAuthor(t, r, token, "夏目漱石")
	aID := authorID(t, author)
	book := createBook(t, r, token, "削除対象", aID, 100)
	id := bookID(t, book)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/books/%d", id), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}
