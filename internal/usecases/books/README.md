# usecases/books

書籍に関するユースケースを配置するディレクトリ。

## ファイル一覧

| ファイル | ユースケース | 概要 |
|---|---|---|
| `get_books.go` | `GetBooksUseCase` | 書籍一覧を取得する |
| `get_book.go` | `GetBookUseCase` | 書籍を1件取得する |
| `create_book.go` | `CreateBookUseCase` | 書籍を作成する |
| `update_book.go` | `UpdateBookUseCase` | 書籍を更新する |
| `delete_book.go` | `DeleteBookUseCase` | 書籍を削除する |

## 依存するリポジトリ

- `domain.BookRepository`

## 各ユースケースの仕様

```go
func (uc *GetBooksUseCase) Execute() ([]domain.Book, error)
func (uc *GetBookUseCase) Execute(id uint) (domain.Book, error)
func (uc *CreateBookUseCase) Execute(input domain.CreateBookInput) (domain.Book, error)
func (uc *UpdateBookUseCase) Execute(id uint, input domain.UpdateBookInput) (domain.Book, error)
func (uc *DeleteBookUseCase) Execute(id uint) error
```

- 対象が見つからない場合は `ErrNotFound` を返す
- `authorId` に対応する著者が存在しない場合は `ErrAuthorNotFound` を返す
