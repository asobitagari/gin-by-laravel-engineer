# usecases

アプリケーション層のユースケースを配置するディレクトリ。
ドメインごとにサブディレクトリを切る。

## services との使い分け

| | usecases | services |
|---|---|---|
| 役割 | 複数操作のフロー制御 | 単一エンティティのビジネスルール |
| 例 | ログイン（認証→トークン発行→DB保存） | プロフィール名変更（メールは変更不可） |

ビジネスルールが存在する操作は `services/` へ。単純なリポジトリ呼び出しのみの操作はハンドラから直接リポジトリを呼ぶ。

## 共通の責務

- HTTP の知識を持たない（`*gin.Context` や `*http.Request` に依存しない）
- バリデーションは行わない（呼び出し元のハンドラ層で実施済みとみなす）
- DB アクセスは直接行わず、`domain/` のリポジトリインターフェース経由で行う
- コンストラクタでリポジトリインターフェースを受け取る（依存性の注入）

## 構成

```
usecases/
  auth/
    login.go
    logout.go
    register.go
    refresh_token.go
    README.md
  authors/
    get_authors.go
    get_author.go
    create_author.go
    update_author.go
    delete_author.go
    README.md
  books/
    get_books.go
    get_book.go
    create_book.go
    update_book.go
    delete_book.go
    README.md
  users/
    get_users.go
    get_user.go
    update_user.go
    delete_user.go
    README.md
```

## 命名規則

```
{動詞}_{対象}.go
```

例: `create_author.go`, `get_books.go`, `login.go`

## 関数・構造体の規約

- `type {Name}UseCase struct { repo domain.XxxRepository }` という構造体を定義
- `func New{Name}UseCase(repo domain.XxxRepository) *{Name}UseCase` でコンストラクタを定義
- `func (uc *{Name}UseCase) Execute(...) (T, error)` でメソッドを定義
- 1 ファイルに 1 ユースケース
- エラーは戻り値の `error` で返す（パニックしない）

## 配置してはいけないもの（全ドメイン共通）

- Gin の `*gin.Context` や `*http.Request` を引数に取る関数
- バリデーション処理
- GORM など DB 実装への直接依存（→ `infrastructure/repositories/` へ）
- ビジネスルールを持つ操作（→ `services/` へ）

## 新規ファイル追加時のチェックリスト

- [ ] ファイル名が `{動詞}_{対象}.go` の形式になっている
- [ ] 構造体とコンストラクタと `Execute` メソッドがある
- [ ] 引数に Gin の型（`*gin.Context` など）が含まれていない
- [ ] バリデーションロジックを含んでいない
- [ ] エラーは戻り値の `error` として返している
