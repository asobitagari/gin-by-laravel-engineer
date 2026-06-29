# usecases/users

ユーザー管理に関するユースケースを配置するディレクトリ。

## ファイル一覧

| ファイル | ユースケース | 概要 |
|---|---|---|
| `get_users.go` | `GetUsersUseCase` | ユーザー一覧を取得する |
| `get_user.go` | `GetUserUseCase` | ユーザーを1件取得する |
| `update_user.go` | `UpdateUserUseCase` | ユーザーを更新する |
| `delete_user.go` | `DeleteUserUseCase` | ユーザーを削除する |

## 依存するリポジトリ

- `domain.UserRepository`

## 各ユースケースの仕様

```go
func (uc *GetUsersUseCase) Execute() ([]domain.User, error)
func (uc *GetUserUseCase) Execute(id uint) (domain.User, error)
func (uc *UpdateUserUseCase) Execute(id uint, input domain.UpdateUserInput) (domain.User, error)
func (uc *DeleteUserUseCase) Execute(id uint) error
```

- 対象が見つからない場合は `ErrNotFound` を返す
