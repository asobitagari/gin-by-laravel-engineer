# Laravel エンジニアの設計手法を Go バックエンドの Gin で試す

Go を本格的に触る機会がなかなかなかったが、いよいよ向き合うことにした。Laravel で培った開発手法や設計を Go + Gin + GORM に落とし込めるのか？を検証するための学習プロジェクトだ。

各レイヤー・各ドメインに README という仕様書を用意し、人にも AI にも開発の起点となるドキュメントを置くアプローチも、あわせて検証している。新しい API を作る前に仕様を README に落とし込み、それを起点に実装していく。新しい仕様が加わればドキュメントを更新し、現在の実装との矛盾がないかを調査・修正する。コーディングの多くを AI に任せられるようになったことで、ドキュメントを書く時間がとれるようになった。そしてそのドキュメントを書くこと自体が開発になる——20年ほど前に理想としていた姿が、ようやく形になり始めた感がある。

Go は型システムが厳格で、インターフェースの扱いや依存性の注入の作法が Laravel とは大きく異なる。Laravel では DI コンテナがリポジトリの解決を自動でやってくれるが、Go では自分でコンストラクタに渡す。依存関係が明示的になる分、設計の意図がコードにそのまま現れる。その違いを楽しんでいる。

書籍・著者管理 API を題材に、Gin の基本的な使い方から JWT 認証・クリーンアーキテクチャまで一通り試す。

## 技術スタック

| | |
|---|---|
| Language | Go |
| Framework | [Gin](https://gin-gonic.com/) |
| Validation | Gin binding（go-playground/validator） |
| ORM | GORM |
| DB | SQLite |
| Auth | JWT（golang-jwt/jwt, HS256）+ リフレッシュトークン |
| Test | testing + testify |

## アーキテクチャ

DDD を意識したレイヤー構成。Laravel に例えると以下のような対応関係。

```
handlers/       ← Controller
validators/     ← FormRequest
usecases/       ← Action クラス（複数操作のフロー制御）
services/       ← ビジネスルールを持つ Domain Service
domain/         ← Interface（Repository パターン）
infrastructure/ ← Eloquent に相当する GORM 実装
middlewares/    ← ミドルウェア
shared/         ← ヘルパー
db/             ← DB 接続・マイグレーション
```

### usecases と services の使い分け

| | usecases | services |
|---|---|---|
| 役割 | 複数操作のフロー制御 | 単一エンティティのビジネスルール |
| 例 | ログイン（認証→トークン発行→DB保存） | プロフィール名変更（メールは変更不可） |

単純な CRUD にサービスを挟むと層が増えるだけになるため、ビジネスルールが存在する操作のみ `services/` に置く。

## セットアップ

```bash
# 環境変数
cp .env.example .env   # JWT_SECRET を設定する

# 依存関係
go mod download

# DB マイグレーション + シードデータ投入
go run cmd/seed/main.go

# 開発サーバー起動
go run cmd/api/main.go
```

## 環境変数

| 変数名 | 説明 | 例 |
|---|---|---|
| `JWT_SECRET` | JWT の署名シークレット（必須） | `openssl rand -hex 32` で生成 |
| `DATABASE_URL` | SQLite ファイルパス（省略時: `sqlite.db`） | `sqlite.db` |

## API

### 認証 `/api/auth`

| メソッド | パス | 概要 |
|---|---|---|
| POST | `/login` | ログイン。`accessToken` と `refreshToken` を返す |
| POST | `/register` | ユーザー登録 |
| POST | `/logout` | リフレッシュトークンを無効化 |
| POST | `/refresh-token` | アクセストークンを再発行 |

### プロフィール `/api/profile` ※要認証

| メソッド | パス | 概要 |
|---|---|---|
| GET | `/` | 自分の情報を取得 |
| PUT | `/` | 名前を変更（メールアドレスは変更不可） |
| PUT | `/password` | パスワードを変更 |

### 著者・書籍・ユーザー

GET は公開。POST / PUT / DELETE は管理者のみ。

| パス | 備考 |
|---|---|
| `/api/authors` | 著者管理 |
| `/api/books` | 書籍管理 |
| `/api/users` | ユーザー管理 |

## テスト

```bash
go test ./...          # 全テスト実行
go test ./... -v       # 詳細出力
```

## 依存性の注入（DI）

各ハンドラはコンストラクタ関数として定義し、依存するリポジトリを引数で受け取る。

```go
// internal/handlers/books.go
type BooksHandler struct {
    repo domain.BookRepository
}

func NewBooksHandler(repo domain.BookRepository) *BooksHandler {
    return &BooksHandler{repo: repo}
}
```

`internal/app/app.go` をコンポジションルートとし、リポジトリの生成と注入をここに集約する。

```go
// internal/app/app.go
bookRepo := repositories.NewGormBookRepository(db)
booksHandler := handlers.NewBooksHandler(bookRepo)
```

ハンドラはドメインインターフェース（`domain.BookRepository` など）にのみ依存する。実装クラス（`GormBookRepository`）はハンドラが知らなくてよい。
