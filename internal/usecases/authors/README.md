# usecases/authors

著者に関するユースケースを配置するディレクトリ。

## ファイル一覧

| ファイル | ユースケース | 概要 |
|---|---|---|
| `get_authors.go` | `GetAuthorsUseCase` | 著者一覧を取得する |
| `get_author.go` | `GetAuthorUseCase` | 著者を1件取得する |
| `create_author.go` | `CreateAuthorUseCase` | 著者を作成する |
| `update_author.go` | `UpdateAuthorUseCase` | 著者を更新する |
| `delete_author.go` | `DeleteAuthorUseCase` | 著者を削除する |

## 依存するリポジトリ

- `domain.AuthorRepository`

## 各ユースケースの仕様

```go
func (uc *GetAuthorsUseCase) Execute() ([]domain.Author, error)
func (uc *GetAuthorUseCase) Execute(id uint) (domain.Author, error)
func (uc *CreateAuthorUseCase) Execute(input domain.CreateAuthorInput) (domain.Author, error)
func (uc *UpdateAuthorUseCase) Execute(id uint, input domain.UpdateAuthorInput) (domain.Author, error)
func (uc *DeleteAuthorUseCase) Execute(id uint) error
```

- 対象が見つからない場合は `ErrNotFound` を返す
