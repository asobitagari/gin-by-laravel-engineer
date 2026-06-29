# middlewares

Gin のミドルウェアを配置するディレクトリ。

## 責務

- リクエストの前処理・横断的な関心事を担う
- 認証・認可・ロギングなど、複数のルートで共通して使う処理を切り出す
- `gin.HandlerFunc` を返す関数として実装する

## 配置すべきファイル一覧

| ファイル名 | 概要 |
|---|---|
| `auth.go` | Authorization ヘッダーを検証し、JWT から userID を Gin コンテキストにセットする |
| `admin.go` | コンテキストの userID を DB で照合し、isAdmin でなければ 403 を返す。`AuthMiddleware` の後に使う |

## 使い方

ミドルウェアはルートハンドラの引数として直接渡す。

```go
// 認証のみ
rg.GET("/", authMiddleware, handler)

// 認証 + 管理者チェック
rg.POST("/", authMiddleware, adminMiddleware, handler)
```

## コンテキストへの値の受け渡し

`AuthMiddleware` はコンテキストに `userID` をセットする。後続ハンドラでは以下のように取得する。

```go
userID := c.GetUint("userID")
```

## 新規ファイル追加時のチェックリスト

- [ ] `gin.HandlerFunc` 型を返す関数として定義されている
- [ ] 単一の責務を持っている
- [ ] 依存するミドルウェアがある場合はこの README に明記している
- [ ] エラー時は `c.AbortWithStatusJSON` で適切な HTTP ステータス（401/403 など）を返している
