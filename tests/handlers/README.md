# tests/handlers

ハンドラの統合テスト。`net/http/httptest` を使い、実際のルーター・ミドルウェア・リポジトリ実装を通したリクエスト全体をテストする。

## 構成

| ファイル | テスト対象 |
|---|---|
| `auth_test.go` | ログイン・登録・ログアウト・トークン更新 |
| `profile_test.go` | プロフィール取得・名前更新・パスワード変更・認証エラー |
| `authors_test.go` | 著者 CRUD・認証・認可 |
| `books_test.go` | 書籍 CRUD・認証・バリデーション |
| `users_test.go` | ユーザー一覧・個別取得・更新・削除・認可 |

## 共通セットアップ

各テストファイルは `TestMain`・`newTestRouter`・`seedAdminUser`・`loginAsAdmin` を共有する（同一パッケージ `handlers_test` 内に定義）。

```go
// テスト用ルーターの作成（インメモリ DB + フル Gin ルーター）
func newTestRouter(t *testing.T) (*gin.Engine, *gorm.DB)

// 管理者ユーザーの作成
func seedAdminUser(t *testing.T, database *gorm.DB)

// 管理者としてログインし accessToken を取得
func loginAsAdmin(t *testing.T, r http.Handler) string
```

## テストの方針

- モックは使わない。実際の GORM リポジトリ実装を使う
- 各テストは `newTestRouter` を呼び出して独立した DB を使う（テスト間で状態を共有しない）
- 認証が必要なテストは `loginAsAdmin` で取得したトークンを `Authorization: Bearer` ヘッダーに付与する
