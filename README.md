# 資格試験 想定問題集アプリ

情報処理技術者試験（基本情報・応用情報）、AWS / Azure / GCP、CCNA などの資格試験に向けた、自分用の想定問題集アプリです。
問題は JSON ファイルで取り込み、分野を選んで解く・間違えた問題を復習する・苦手を優先して出題する、といった使い方を想定しています。

問題集ファイルの形式と、Claude に問題を作らせるときの指示文は [questionbank/README.md](questionbank/README.md) を参照してください。

全体の方針と作業一覧は [#12](https://github.com/t2aking/exam_app/issues/12) を参照してください。

## 技術構成

- [Laravel for Go](https://laravel.com/go/docs)（`go.laravel.com` のバージョンは `go.mod` で固定）
- Inertia + React + TypeScript + Tailwind CSS（スターターキット標準）
- SQLite（DB ファイルは `storage/database.sqlite`）
- 開発環境は Docker（Go 1.27 / Node.js 24 / Laravel CLI 入り）。Mac に Go や Laravel CLI を入れる必要はありません

## 開発環境の立ち上げ

必要なもの: Docker Desktop

```sh
# 1. 環境変数ファイルを作る
cp .env.example .env

# 2. イメージをビルドし、依存関係を入れる
docker compose build
docker compose run --rm app npm ci

# 3. アプリケーションキーを作り、DB を作る
docker compose run --rm app laravel key:generate
docker compose run --rm app laravel migrate

# 4. ログイン用のアカウントを作る（1 つだけ作れます。パスワードは入力を求められます）
docker compose run --rm app laravel user:create --name=わたし --email=me@example.com

# 5. 開発サーバーを起動する（Go のサーバー・キューワーカー・Vite がまとめて起動）
docker compose up
```

`user:create` の名前とメールアドレスは、オプションを省くと入力を求められます。ただし Laravel Go 0.3 の入力欄は、日本語をまとめて入力すると文字化けすることがあります（化けた場合は入力し直しを求めます）。日本語の名前はオプションで指定するのが確実です。

http://localhost:8000 を開くとホーム画面が表示されます。試験ごとの分野別の正答率と復習待ちの数を確認でき、ここから「分野を選んで解く」「復習」「苦手を優先」を始められます。問題の取り込みは http://localhost:8000/question-imports/create から行います（[questionbank/examples/sample.json](questionbank/examples/sample.json) で試せます）。`.go` ファイルや `.env` を変更すると自動で再ビルドされ、フロントエンドの変更はホットリロードされます。

## よく使うコマンド

コンテナ内でコマンドを実行します。開発サーバーを起動中なら `run --rm` の代わりに `exec` も使えます。

| やりたいこと | コマンド |
|---|---|
| テスト | `docker compose run --rm app go test ./...` |
| Go の静的チェック | `docker compose run --rm app go vet ./...` |
| フロントの lint / 整形 / 型チェック | `docker compose run --rm app npm run check` |
| 問題集ファイルのチェック（取り込みはしない） | `docker compose run --rm app laravel questions:check <ファイル>` |
| マイグレーション | `docker compose run --rm app laravel migrate` |
| ルート一覧 | `docker compose run --rm app laravel route:list` |
| コマンド一覧 | `docker compose run --rm app laravel list` |
| コンテナのシェルに入る | `docker compose run --rm app bash` |

## データのバックアップ

学習記録はすべて `storage/database.sqlite` に入っています。このファイルをコピーすればバックアップになります（Git の管理対象外です）。

コピーや Mac 側からの `sqlite3` での操作は、開発サーバーを止めてから行ってください。コンテナが DB を開いている間に Mac 側から開くと、ロックが共有されず `disk I/O error` になったり、DB が壊れたりすることがあります。

## Laravel Go の更新

Laravel Go は 0.x のベータ版で、1.0 までに破壊的変更が入る可能性があります。更新するときは、同梱の `upgrade.md` を確認しながら意識的に行います（手順は `.agents/skills/upgrading-laravel-go/` を参照）。

Laravel CLI のバージョンは `docker/Dockerfile` の `LARAVEL_CLI_VERSION` で固定しています。

## vite-plus の更新

`vite-plus` は、対応する `vite` 本体（`package.json` で `npm:@voidzero-dev/vite-plus-core@…` という別名で固定）と同じ組み合わせで上げる必要があります。Dependabot は別名を書き換えられないので、この 2 つは Dependabot の対象外にしていて、手動で更新します。

1. 上げたいバージョンが必要とする `vite` 本体を調べる: `docker compose run --rm app npm view vite-plus@<バージョン> dependencies.vite`
2. `package.json` の `vite-plus` と、`vite`（`dependencies` と `overrides` の 2 か所）を書き換える
3. `docker compose run --rm app npm install` のあと、`npm run check` と `npm run build` が通ることを確認する
