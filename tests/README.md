# tests

Go の標準 `testing` パッケージによるテストを配置するディレクトリ。`internal/` の構造に合わせてサブディレクトリを切る。

## 構成

```
tests/
  handlers/      # ハンドラの統合テスト（net/http/httptest を使用）
    auth_test.go
    profile_test.go
    authors_test.go
    books_test.go
    users_test.go
    README.md
  middlewares/   # ミドルウェアの単体テスト
    auth_test.go
    admin_test.go
  validators/    # バリデーション構造体の単体テスト
    auth_test.go
    authors_test.go
    books_test.go
    README.md
  setup_test.go  # テスト共通セットアップ（未使用・各サブパッケージが独自に定義）
```

## 実行

```bash
go test ./...          # 全テスト実行
go test ./... -v       # 詳細出力
go test ./tests/...    # tests/ 配下のみ
```

## テスト環境

- DB はインメモリ SQLite（`DATABASE_URL=:memory:`）
- 各テストパッケージの `TestMain` でモードと環境変数を設定する
- 各テストは独立した DB インスタンスを使う（`newTestRouter` の呼び出しごとに新規 DB）

## ハンドラテストの方針

ハンドラのテストは実際のリポジトリ実装を使って統合的に行う（モックを使わない）。`app.NewRouter` にインメモリ DB を渡すことで、本番と同じルーティング・ミドルウェア構成のまま httptest でリクエストを送る。

```go
func TestAuthors_Create_AsAdmin(t *testing.T) {
    r, database := newTestRouter(t)  // インメモリ DB + フル Gin ルーター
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
```

## バリデータテストの方針

バリデータテストは `gin.CreateTestContext` を使い、`ShouldBindJSON` が期待通りに成功・失敗するかを確認する。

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
```
