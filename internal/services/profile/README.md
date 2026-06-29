# services/profile

ログインユーザー自身のプロフィールに関するドメインサービス。

> 共通規約は [../README.md](../README.md) を参照。

## 配置すべきファイル一覧

| ファイル名 | 概要 | ビジネスルール |
|---|---|---|
| `update_profile_name.go` | ログインユーザーの名前を変更する | メールアドレスは変更不可 |
| `update_password.go` | パスワードを変更する | 現在のパスワードの確認が必要 |

## 配置しないもの

- プロフィール取得（`repo.FindByID()` を呼ぶだけ → `handlers/profile.go` から直接呼ぶ）
