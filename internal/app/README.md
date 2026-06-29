# app

コンポジションルート。リポジトリ・ミドルウェア・ハンドラの生成と組み立てをここに集約する。

## ファイル構成

| ファイル | 概要 |
|---|---|
| `app.go` | `NewRouter(db)` と `Run()` を定義する |

## 責務

- リポジトリ実装（`infrastructure/repositories/`）をインスタンス化する
- ミドルウェアを生成する
- 各ハンドラにリポジトリを渡してインスタンス化する（依存性の注入）
- Gin のルーターにルートグループを登録する

## NewRouter

```go
func NewRouter(database *gorm.DB) *gin.Engine {
    userRepo         := repositories.NewGormUserRepository(database)
    authorRepo       := repositories.NewGormAuthorRepository(database)
    bookRepo         := repositories.NewGormBookRepository(database)
    refreshTokenRepo := repositories.NewGormRefreshTokenRepository(database)

    auth  := middlewares.AuthMiddleware()
    admin := middlewares.AdminMiddleware(userRepo)

    r   := gin.Default()
    api := r.Group("/api")

    handlers.NewAuthHandler(userRepo, refreshTokenRepo).Register(api.Group("/auth"))
    handlers.NewProfileHandler(userRepo).Register(api.Group("/profile"), auth)
    handlers.NewAuthorsHandler(authorRepo).Register(api.Group("/authors"), auth, admin)
    handlers.NewBooksHandler(bookRepo).Register(api.Group("/books"), auth, admin)
    handlers.NewUsersHandler(userRepo).Register(api.Group("/users"), auth, admin)

    return r
}
```

- `NewRouter` は `*gorm.DB` を受け取り `*gin.Engine` を返す
- テストでは `NewRouter(database)` にインメモリ DB を渡すことで、本番と同じ構成のままテストできる
- `Run()` を呼ばなくてもルーターを組み立てられるため、テストが `Run()` に依存しない

## Run

```go
func Run() {
    _ = godotenv.Load()
    database, _ := db.Open()
    db.Migrate(database)
    NewRouter(database).Run(":" + port)
}
```

- `.env` を読み込み、DB を開き、マイグレーションを実行してサーバーを起動する
- `PORT` 環境変数が未設定の場合は `8080` を使用する
