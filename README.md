# ghs - Ghostty Session Manager

Ghostty ターミナルのセッション（ウィンドウ/ペイン/ディレクトリ/実行中プロセス）を保存・復元する CLI ツールです。

## インストール

```bash
# ソースからビルド
make build
# PATH に配置
cp bin/ghs /usr/local/bin/

# または go install
make install
```

## 使い方

```bash
# 現在の Ghostty セッションを保存
ghs save myproject

# 保存済みセッション一覧
ghs ls

# セッションを復元
ghs load myproject

# セッションを削除
ghs delete myproject

# ヘルプ
ghs help
```

**詳細な使い方は [docs/usage.md](docs/usage.md) を参照してください。**

## 保存される情報

- ウィンドウ数とタイトル
- 各ペインの作業ディレクトリ（cwd）
- 各ペインで実行中のフォアグラウンドプロセス（コマンド + 引数）

## セッション保存先

`~/.config/ghs/sessions/` に JSON 形式で保存されます。

## 前提条件

- macOS のみ対応
- Ghostty ターミナルがインストール済み
- `ghs load` の使用時には **アクセシビリティ権限** が必要です
  - システム設定 > プライバシーとセキュリティ > アクセシビリティ からターミナルアプリに権限を付与してください

## 制約事項

- スプリットの方向（水平/垂直）は保存できません（Ghostty API の制約）
- ウィンドウとペインの対応付けは推定ベースです
- 復元はキーストローク送信で行うため、Ghostty のデフォルトキーバインドが前提です
- プロセスの内部状態（エディタのバッファ等）は復元されません
