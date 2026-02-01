# Emotional Notebook

感情分析機能付きのプライベート日記webアプリ

## 概要

Emotional Notebookは、日記の内容から自動的に感情スコアを算出するユニークな日記アプリです。
カレンダーUIから日記を入力し、保存時に自動的に感情分析が行われます。

## 機能

- 📅 カレンダーUIからの日記入力
- 📝 日記の作成・編集・削除
- 💾 一時保存（下書き）機能
- 🎭 感情スコア自動判定（Python連携）
- 📷 画像アップロード機能
- 🔐 簡易認証機能
- 📊 日記一覧表示

## 技術スタック

- **バックエンド**: Go
- **データベース**: SQLite
- **感情分析**: Python
- **フロントエンド**: HTML/CSS/JavaScript

## セットアップ

### 必要な環境

- Go 1.25以上
- Python 3.x

### インストール

1. リポジトリをクローン
```bash
git clone <repository-url>
cd emotional-notebook
```

2. 依存パッケージのインストール
```bash
go mod download
```

3. サーバーの起動
```bash
go run main.go
```

デフォルトでは `http://localhost:8080` で起動します。

### オプション

- `-port` または `-p`: ポート番号を指定（デフォルト: 8080）
- `-db`: データベースファイルのパスを指定（デフォルト: emotional_notebook.db）

例:
```bash
go run main.go -port 3000 -db my_diary.db
```

## 使い方

1. 初回起動時は新規登録を行います
2. ログイン後、カレンダーから日付を選択して日記を書きます
3. 日記を保存すると、自動的に感情スコアが算出されます
4. 下書きとして保存することも可能です
5. 過去の日記は一覧から確認・編集できます

## プロジェクト構造

```
emotional-notebook/
├── main.go                 # エントリーポイント
├── go.mod                  # Goモジュール定義
├── internal/
│   ├── auth/              # 認証機能
│   ├── database/          # データベース操作
│   ├── handlers/          # HTTPハンドラー
│   ├── models/            # データモデル
│   └── python/            # Python連携
├── static/
│   ├── css/               # スタイルシート
│   ├── js/                # JavaScript
│   └── uploads/           # アップロード画像
├── templates/             # HTMLテンプレート
└── python/
    └── emotion_analyzer.py # 感情分析スクリプト
```

## データベース

SQLiteを使用しています。初回起動時に自動的にテーブルが作成されます。

### テーブル構造

- `users`: ユーザー情報
- `diaries`: 日記データ

## 感情分析

Pythonスクリプト (`python/emotion_analyzer.py`) を使用して感情スコアを算出します。
スコアは -1.0（非常にネガティブ）から 1.0（非常にポジティブ）の範囲で返されます。

## デプロイ

将来的にEC2、S3、ECSに配置することを想定しています。
現在の実装はローカル開発用ですが、本番環境への移行が容易な構成になっています。

## ライセンス

MIT License

## 作者

Emotional Notebook Development Team
