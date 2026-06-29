# infrastructure

インフラ層。`domain/` で定義したリポジトリインターフェースの具体的な実装を配置する。

## 責務

- `domain/` のリポジトリインターフェースを実装する
- DB アクセス（GORM）や外部サービス呼び出しはこの層で行う
- `usecases/` や `domain/` はこの層を知らない（依存の方向は infrastructure → domain）

## 構成

```
infrastructure/
  repositories/
    gorm_author_repository.go
    gorm_book_repository.go
    gorm_refresh_token_repository.go
    gorm_user_repository.go
```

## GORM モデル

GORM のモデル（DB マッピング用構造体）は `internal/db/models.go` にパブリック構造体として定義する。
リポジトリはこれを `db.AuthorModel` のように `db` パッケージから import して使い、ドメイン型へ変換して返す。
ドメイン層に GORM タグを混入させない。

```go
// internal/db/models.go
type AuthorModel struct {
    gorm.Model
    Name  string
    Email *string
}

// infrastructure/repositories/gorm_author_repository.go
import "github.com/asobitagari/gin-by-laravel-engineer/internal/db"

var models []db.AuthorModel
r.db.Find(&models)
```

## 命名規則

```
gorm_{対象}_repository.go
```

例: `gorm_author_repository.go`

## 新規ファイル追加時のチェックリスト

- [ ] ファイル名が `gorm_{対象}_repository.go` の形式になっている
- [ ] `domain/` のリポジトリインターフェースを実装している（`var _ domain.XxxRepository = (*GormXxxRepository)(nil)` でコンパイル時チェック）
- [ ] インターフェースで定義された全メソッドを実装している
- [ ] 対象が見つからない場合は `gorm.ErrRecordNotFound` を検出して適切なエラーを返している
- [ ] GORM モデルは `internal/db/models.go` に定義されており、リポジトリはドメイン型に変換して返している
- [ ] ビジネスロジックを含んでいない（→ `usecases/` へ）
