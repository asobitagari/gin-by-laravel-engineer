# migrations

## 現在の方針

GORM の `AutoMigrate` を採用している。アプリ起動時・シード実行時に自動的にスキーマが適用される。

```go
// internal/db/db.go
db.AutoMigrate(&AuthorModel{}, &BookModel{}, &UserModel{}, &RefreshTokenModel{})
```

`AutoMigrate` はカラムの追加・型変更には対応するが、カラム削除・カラム名変更は行わない。
開発初期のスキーマが流動的な段階では AutoMigrate で十分と判断している。

## 将来的な移行先

本番運用やチーム開発でスキーマ変更の履歴管理が必要になった場合は `golang-migrate/migrate` への移行を検討する。

```bash
# golang-migrate を使う場合のマイグレーション実行イメージ
migrate -path migrations/ -database "sqlite3://sqlite.db" up
```

その際はこのディレクトリに `{version}_{description}.up.sql` / `{version}_{description}.down.sql` 形式のファイルを配置する。
