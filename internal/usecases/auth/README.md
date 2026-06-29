# usecases/auth

認証に関するユースケースを配置するディレクトリ。

## ファイル一覧

| ファイル | ユースケース | 概要 |
|---|---|---|
| `login.go` | `LoginUseCase` | メールアドレスとパスワードで認証し、アクセストークンとリフレッシュトークンを返す |
| `register.go` | `RegisterUseCase` | 新規ユーザーを作成する |
| `logout.go` | `LogoutUseCase` | リフレッシュトークンを無効化する |
| `refresh_token.go` | `RefreshTokenUseCase` | リフレッシュトークンを検証し、新しいアクセストークンを発行する |

## 依存するリポジトリ

- `domain.UserRepository`
- `domain.RefreshTokenRepository`

## 各ユースケースの仕様

### LoginUseCase

```go
type LoginInput struct {
    Email    string
    Password string
}

type LoginOutput struct {
    AccessToken  string
    RefreshToken string
}

func (uc *LoginUseCase) Execute(input LoginInput) (LoginOutput, error)
```

- `UserRepository.FindByEmail` でユーザーを取得
- `shared.VerifyPassword` でパスワードを検証
- `shared.GenerateAccessToken` でアクセストークンを生成
- `shared.GenerateRefreshToken` でリフレッシュトークンを生成
- `RefreshTokenRepository.Create` でリフレッシュトークンを保存
- ユーザーが存在しない・パスワードが一致しない場合は `ErrInvalidCredentials` を返す

### RegisterUseCase

```go
type RegisterInput struct {
    Name     string
    Email    string
    Password string
}

func (uc *RegisterUseCase) Execute(input RegisterInput) (domain.User, error)
```

- `shared.HashPassword` でパスワードをハッシュ化
- `UserRepository.Create` でユーザーを作成
- メールアドレス重複の場合は `ErrEmailAlreadyExists` を返す

### LogoutUseCase

```go
func (uc *LogoutUseCase) Execute(token string) error
```

- `RefreshTokenRepository.DeleteByToken` でリフレッシュトークンを削除

### RefreshTokenUseCase

```go
type RefreshTokenOutput struct {
    AccessToken string
}

func (uc *RefreshTokenUseCase) Execute(refreshToken string) (RefreshTokenOutput, error)
```

- `RefreshTokenRepository.FindByToken` でリフレッシュトークンを検証
- 有効期限切れの場合は `ErrTokenExpired` を返す
- `shared.GenerateAccessToken` で新しいアクセストークンを生成
