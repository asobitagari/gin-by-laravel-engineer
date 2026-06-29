# handlers

HTTP ハンドラを配置するディレクトリ。

## 責務

- HTTP リクエストの受け取りとレスポンスの返却
- バリデーション（`validators/` のスキーマと gin binding）の適用
- ミドルウェアの適用
- UseCase を呼び出してビジネスロジックを委譲する

## 配置すべきファイル一覧

| ファイル名 | マウントパス | 認証 |
|---|---|---|
| `auth.go` | `/api/auth` | 不要 |
| `profile.go` | `/api/profile` | 全ルート（`AuthMiddleware`） |
| `authors.go` | `/api/authors` | GET 不要 / POST・PUT・DELETE は `AuthMiddleware` + `AdminMiddleware` |
| `books.go` | `/api/books` | GET 不要 / POST・PUT・DELETE は `AuthMiddleware` + `AdminMiddleware` |
| `users.go` | `/api/users` | GET 不要 / POST・PUT・DELETE は `AuthMiddleware` + `AdminMiddleware` |

## エンドポイント一覧

### `/api/auth`
| メソッド | パス | 概要 |
|---|---|---|
| POST | `/login` | ログイン。アクセストークンとリフレッシュトークンを返す |
| POST | `/register` | 新規ユーザー登録 |
| POST | `/logout` | リフレッシュトークンを無効化 |
| POST | `/refresh-token` | リフレッシュトークンで新しいアクセストークンを発行 |

### `/api/profile`
| メソッド | パス | 概要 |
|---|---|---|
| GET | `/` | ログインユーザー自身の情報取得 |
| PUT | `/` | プロフィール（name）更新 |
| PUT | `/password` | パスワード変更 |

### `/api/authors` / `/api/books` / `/api/users`
| メソッド | パス | 概要 |
|---|---|---|
| GET | `/` | 一覧取得（公開） |
| GET | `/:id` | 個別取得（公開） |
| POST | `/` | 作成（管理者のみ） |
| PUT | `/:id` | 更新（管理者のみ） |
| DELETE | `/:id` | 削除（管理者のみ） |

## 構造体と依存性の注入

```go
type BooksHandler struct {
    getBooks    *usecases.GetBooksUseCase
    getBook     *usecases.GetBookUseCase
    createBook  *usecases.CreateBookUseCase
    updateBook  *usecases.UpdateBookUseCase
    deleteBook  *usecases.DeleteBookUseCase
}

func NewBooksHandler(repo domain.BookRepository) *BooksHandler {
    return &BooksHandler{
        getBooks:   usecases.NewGetBooksUseCase(repo),
        // ...
    }
}
```

## ルート登録

各ハンドラは `Register` メソッドでルートを登録する。

```go
func (h *BooksHandler) Register(rg *gin.RouterGroup, auth gin.HandlerFunc, admin gin.HandlerFunc) {
    rg.GET("", h.Index)
    rg.GET("/:id", h.Show)
    rg.POST("", auth, admin, h.Create)
    rg.PUT("/:id", auth, admin, h.Update)
    rg.DELETE("/:id", auth, admin, h.Delete)
}
```

> **注意:** ルートグループの先頭パスは `"/"` ではなく `""` を使う。`"/"` にすると Gin が `GET /api/authors` に対して `301 Moved Permanently` を返し、クライアントが `/api/authors/` にリダイレクトされてしまう。

## 規約

- ハンドラにビジネスロジックを書かない（→ `usecases/` へ委譲）
- バリデーションは `validators/` のスキーマと `c.ShouldBindJSON` を使う
- エラーハンドリングはハンドラレベルで行い、適切なステータスコードを返す

## 新規ファイル追加時のチェックリスト

- [ ] `internal/app/app.go` でルートが登録されている
- [ ] バリデーションに `validators/` のスキーマを使っている
- [ ] ビジネスロジックを UseCase に委譲している
- [ ] 認証・認可が必要なルートにミドルウェアを適用している
