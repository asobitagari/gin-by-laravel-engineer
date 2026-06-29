# shared

アプリケーション全体で共有するユーティリティを配置するディレクトリ。

## 責務

- ドメインや層に依存しない純粋なユーティリティ関数を提供する
- 暗号処理・トークン生成など、複数の層から利用される共通処理を担う

## 配置すべきファイル一覧

| ファイル名 | 概要 |
|---|---|
| `password.go` | bcrypt によるパスワードのハッシュ化と検証 |
| `token.go` | JWT の生成・検証（HS256）、リフレッシュトークンの生成 |

## 各ファイルの概要

### `password.go`

`golang.org/x/crypto/bcrypt` を使ったパスワード処理。

```go
HashPassword(password string) (string, error)
VerifyPassword(password, hashed string) error
```

### `token.go`

`github.com/golang-jwt/jwt/v5` を使った JWT 処理。アルゴリズムは HS256 固定。シークレットは `JWT_SECRET` 環境変数から取得する。

```go
GenerateAccessToken(userID uint) (string, error)   // 有効期限 15分
VerifyAccessToken(token string) (uint, error)       // userID を返す。失敗時はエラー
GenerateRefreshToken() (string, error)              // 32 バイトのランダム hex 文字列
RefreshTokenExpiresAt() time.Time                   // 現在時刻から 30 日後
```

## 配置してはいけないもの

- ドメイン固有の型やロジック（→ `domain/` または `usecases/` へ）
- DB アクセス（→ `infrastructure/repositories/` へ）
- Gin の型への依存

## 新規ファイル追加時のチェックリスト

- [ ] 特定のドメインに依存していない
- [ ] 外部ライブラリへの依存は最小限に抑えている
- [ ] 純粋な関数として実装されている（副作用は DB アクセスなし）
