# db

DB の接続・マイグレーション・シードを配置するディレクトリ。

## ファイル構成

| ファイル名 | 概要 |
|---|---|
| `db.go` | DB 接続。`DATABASE_URL` 環境変数のパスに SQLite を作成する |
| `seed.go` | 開発用初期データ投入スクリプト |

## テーブル定義

### `authors`

| カラム | 型 | 制約 |
|---|---|---|
| `id` | integer | PK, AUTO INCREMENT |
| `name` | text | NOT NULL |
| `email` | text | nullable |
| `created_at` | datetime | NOT NULL |
| `updated_at` | datetime | NOT NULL |
| `deleted_at` | datetime | nullable（soft delete） |

### `books`

| カラム | 型 | 制約 |
|---|---|---|
| `id` | integer | PK, AUTO INCREMENT |
| `title` | text | NOT NULL |
| `author_id` | integer | NOT NULL, FK → `authors.id` |
| `price` | integer | NOT NULL |
| `created_at` | datetime | NOT NULL |
| `updated_at` | datetime | NOT NULL |
| `deleted_at` | datetime | nullable（soft delete） |

### `users`

| カラム | 型 | 制約 |
|---|---|---|
| `id` | integer | PK, AUTO INCREMENT |
| `name` | text | NOT NULL |
| `email` | text | NOT NULL, UNIQUE |
| `password` | text | NOT NULL（bcrypt ハッシュ） |
| `is_admin` | integer(boolean) | NOT NULL, DEFAULT false |
| `created_at` | datetime | NOT NULL |
| `updated_at` | datetime | NOT NULL |
| `deleted_at` | datetime | nullable（soft delete） |

### `refresh_tokens`

| カラム | 型 | 制約 |
|---|---|---|
| `id` | integer | PK, AUTO INCREMENT |
| `user_id` | integer | NOT NULL, FK → `users.id` ON DELETE CASCADE |
| `token` | text | NOT NULL, UNIQUE |
| `expires_at` | datetime | NOT NULL |
| `created_at` | datetime | NOT NULL |

## マイグレーション

GORM の `AutoMigrate` を使用する。

```go
db.AutoMigrate(&AuthorModel{}, &BookModel{}, &UserModel{}, &RefreshTokenModel{})
```

マイグレーション + シードデータ投入（`cmd/seed/main.go` が両方を行う）:

```bash
go run cmd/seed/main.go
```

## テスト時の DB

`DATABASE_URL=:memory:` を設定するとインメモリ SQLite で動作する。
テストの `TestMain` で自動的に設定・マイグレーション済みの DB を用意する。
