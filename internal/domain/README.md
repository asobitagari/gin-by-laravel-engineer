# domain

ドメイン層。ビジネスの概念とリポジトリのインターフェースを定義する。

## 責務

- リポジトリインターフェース（抽象）を定義する
- ドメイン固有の型（エンティティ型・入力型）を定義する
- DB・Gin・外部サービスなど、いかなる実装にも依存しない

## 構成

ドメインごとにファイルを切る。

```
domain/
  author.go
  book.go
  user.go
  refresh_token.go
```

## 各ファイルに含めるもの

- エンティティ型（`Author`, `Book`, `User` など）
- 入力型（`CreateAuthorInput`, `UpdateAuthorInput` など）
- リポジトリインターフェース（`AuthorRepository` など）

## エンティティ型・リポジトリ定義

### Author (`author.go`)

```go
type Author struct {
    ID    uint
    Name  string
    Email *string
}

type CreateAuthorInput struct {
    Name  string
    Email *string
}

type UpdateAuthorInput struct {
    Name  string
    Email *string
}

type AuthorRepository interface {
    FindAll() ([]Author, error)
    FindByID(id uint) (Author, error)
    Create(input CreateAuthorInput) (Author, error)
    Update(id uint, input UpdateAuthorInput) (Author, error)
    Delete(id uint) error
}
```

### Book (`book.go`)

```go
type Book struct {
    ID       uint
    Title    string
    AuthorID uint
    Price    int
}

type CreateBookInput struct {
    Title    string
    AuthorID uint
    Price    int
}

type UpdateBookInput struct {
    Title    string
    AuthorID uint
    Price    int
}

type BookRepository interface {
    FindAll() ([]Book, error)
    FindByID(id uint) (Book, error)
    Create(input CreateBookInput) (Book, error)
    Update(id uint, input UpdateBookInput) (Book, error)
    Delete(id uint) error
}
```

### User (`user.go`)

```go
type User struct {
    ID      uint
    Name    string
    Email   string
    IsAdmin bool
}

type UserWithPassword struct {
    User
    Password string
}

type CreateUserInput struct {
    Name     string
    Email    string
    Password string
    IsAdmin  bool
}

type UpdateUserInput struct {
    Name    string
    Email   string
    IsAdmin bool
}

type UserRepository interface {
    FindAll() ([]User, error)
    FindByID(id uint) (User, error)
    FindByEmail(email string) (UserWithPassword, error)
    Create(input CreateUserInput) (User, error)
    Update(id uint, input UpdateUserInput) (User, error)
    UpdatePassword(id uint, hashedPassword string) error
    Delete(id uint) error
}
```

### RefreshToken (`refresh_token.go`)

```go
type RefreshToken struct {
    UserID    uint
    ExpiresAt time.Time
}

type RefreshTokenRepository interface {
    Create(userID uint, token string, expiresAt time.Time) error
    FindByToken(token string) (*RefreshToken, error)
    DeleteByToken(token string) error
    DeleteByUserID(userID uint) error
}
```

## 配置してはいけないもの

- GORM や database/sql などDB実装への依存（→ `infrastructure/repositories/` へ）
- Gin の型への依存
- ビジネスロジックの実装（→ `usecases/` へ）

## 新規ファイル追加時のチェックリスト

- [ ] `import` に外部ライブラリが含まれていない（標準ライブラリは可）
- [ ] インターフェースと型定義のみで、実装コードがない
- [ ] ドメイン名に対応するファイル名になっている
