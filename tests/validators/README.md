# tests/validators

バリデーション構造体（`validators/` パッケージ）の単体テスト。
`gin.CreateTestContext` と `ShouldBindJSON` を使い、binding タグが期待通りに動くことを確認する。

## 構成

| ファイル | テスト対象 |
|---|---|
| `auth_test.go` | `LoginRequest`, `RegisterRequest`, `LogoutRequest`, `RefreshTokenRequest` |
| `authors_test.go` | `CreateAuthorRequest`, `UpdateAuthorRequest` |
| `books_test.go` | `CreateBookRequest`, `UpdateBookRequest` |
| `profile_test.go` | `UpdateProfileRequest`, `UpdatePasswordRequest` |
| `users_test.go` | `UpdateUserRequest` |

## テストパターン

各バリデータに対して以下の2パターンを書く：

- **Valid** — 必須フィールドがすべて揃っている → `NoError`
- **Missing** / **Invalid** — 必須フィールドが欠けている・フォーマット不正 → `Error`

```go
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
```
