# validators

ハンドラで使用するリクエスト用構造体（バリデーションスキーマ）を配置するディレクトリ。

## 責務

- リクエストボディ・クエリパラメータ・パスパラメータのバリデーション構造体を定義する
- `binding` タグによるバリデーションルールの宣言のみを行い、ビジネスロジックを含まない
- ハンドラ層で `c.ShouldBindJSON(&req)` と組み合わせて使用する

## 命名規則

ファイル名はドメイン名（ハンドラ名）に合わせる。

```
{ドメイン}.go
```

例: `auth.go`, `authors.go`, `books.go`

構造体名は用途がわかるように命名する。

```
{動詞}{対象}Request
```

例: `CreateAuthorRequest`, `UpdateBookRequest`, `LoginRequest`

## 配置すべきファイル一覧

| ファイル名 | 概要 |
|---|---|
| `auth.go` | 認証系エンドポイントのリクエスト構造体 |
| `authors.go` | 著者エンドポイントのリクエスト構造体 |
| `books.go` | 書籍エンドポイントのリクエスト構造体 |
| `profile.go` | ログインユーザー自身のプロフィール更新・パスワード変更リクエスト構造体 |
| `users.go` | ユーザー管理エンドポイントのリクエスト構造体 |

## 各スキーマのバリデーションルール

### `auth.go`

| 構造体 | フィールド | ルール |
|---|---|---|
| `LoginRequest` | Email | `binding:"required,email"` |
| `LoginRequest` | Password | `binding:"required,min=1"` |
| `RegisterRequest` | Email | `binding:"required,email"` |
| `RegisterRequest` | Password | `binding:"required,min=8"` |
| `LogoutRequest` | Token | `binding:"required,min=1"` |
| `RefreshTokenRequest` | RefreshToken | `binding:"required,min=1"` |

### `authors.go`

| 構造体 | フィールド | ルール |
|---|---|---|
| `CreateAuthorRequest` | Name | `binding:"required,min=1,max=100"` |
| `CreateAuthorRequest` | Email | `binding:"omitempty,email"` |
| `UpdateAuthorRequest` | Name | `binding:"required,min=1,max=100"` |
| `UpdateAuthorRequest` | Email | `binding:"omitempty,email"` |

### `books.go`

| 構造体 | フィールド | ルール |
|---|---|---|
| `CreateBookRequest` | Title | `binding:"required,min=1"` |
| `CreateBookRequest` | AuthorID | `binding:"required,min=1"` |
| `CreateBookRequest` | Price | `binding:"required,min=1"` |
| `UpdateBookRequest` | Title | `binding:"required,min=1"` |
| `UpdateBookRequest` | AuthorID | `binding:"required,min=1"` |
| `UpdateBookRequest` | Price | `binding:"required,min=1"` |

### `profile.go`

| 構造体 | フィールド | ルール |
|---|---|---|
| `UpdateProfileRequest` | Name | `binding:"required,min=1,max=100"` |
| `UpdatePasswordRequest` | CurrentPassword | `binding:"required,min=1"` |
| `UpdatePasswordRequest` | NewPassword | `binding:"required,min=8"` |

### `users.go`

| 構造体 | フィールド | ルール |
|---|---|---|
| `UpdateUserRequest` | Name | `binding:"required,min=1,max=100"` |
| `UpdateUserRequest` | Email | `binding:"required,email"` |
| `UpdateUserRequest` | IsAdmin | （タグなし。`false` が有効値のため `required` は付けない） |

## 配置してはいけないもの

- ビジネスロジックや条件分岐
- DB アクセスを伴うカスタムバリデーション（→ useCase 層へ）
- Gin の `*gin.Context` への依存

## 新規ファイル追加時のチェックリスト

- [ ] ファイル名が対応するドメイン名になっている
- [ ] 構造体名が `{動詞}{対象}Request` の形式になっている
- [ ] `binding` タグでバリデーションルールが宣言されている
- [ ] ビジネスロジックを含んでいない
