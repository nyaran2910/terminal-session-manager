# AGENTS.md — ghs エージェント向けガイド

## 概要
- **ghs** (Ghostty Session Manager): Ghostty ターミナルのセッションを保存・復元する macOS 専用 CLI ツール
- 言語: **Go** (CGo 使用) / CLI フレームワーク: **cobra**
- セッション保存形式: JSON (`~/.config/ghs/sessions/`)

## ディレクトリ構成
```
├── main.go                        # エントリポイント
├── cmd/                           # cobra コマンド定義
│   ├── root.go                    # ルートコマンド + バージョン
│   ├── save.go                    # ghs save <name>
│   ├── load.go                    # ghs load <name>
│   ├── ls.go                      # ghs ls
│   └── delete.go                  # ghs delete <name>
├── internal/
│   ├── ghostty/
│   │   ├── process.go             # CGo: プロセスツリー解析 (proc_pidinfo, proc_listchildpids)
│   │   ├── applescript.go         # AppleScript 実行 (osascript 経由)
│   │   └── restore.go            # セッション復元 (キーストローク送信)
│   ├── session/
│   │   ├── model.go               # Session/Window/Pane 型定義
│   │   ├── store.go               # JSON 読み書き (atomic write)
│   │   └── store_test.go          # ストアのテスト
│   └── config/
│       └── paths.go               # 設定ディレクトリパス解決
├── Makefile
├── go.mod / go.sum
└── docs/requirement.md
```

## ビルド・テスト・Lint コマンド

```bash
make build              # bin/ghs にビルド
make test               # go test ./...
make test-verbose       # go test -v ./...
make lint               # golangci-lint run
make fmt                # go fmt + goimports
make vet                # go vet ./...
make install            # go install
make clean              # bin/ 削除
```

### 単一テストの実行
```bash
make test-single RUN=TestSaveAndLoad PKG=./internal/session
# または直接:
go test -v -run TestSaveAndLoad ./internal/session
```

### ビルドには CGo が必要
- macOS の `libproc.h` を使用するため `CGO_ENABLED=1` が必須（デフォルトで有効）
- クロスコンパイルは不可（macOS 専用ツール）

## コードスタイルガイドライン

### インポート順序
標準ライブラリ → サードパーティ → ローカルパッケージの3ブロックに分ける。
```go
import (
    "fmt"
    "os"

    "github.com/spf13/cobra"

    "github.com/nyaran/ghs/internal/session"
)
```

### フォーマット
- `go fmt` / `goimports` を適用すること
- 改行コードは LF、末尾スペース禁止

### 命名規則
- Go 標準に従う: `CamelCase` (エクスポート), `camelCase` (非エクスポート)
- 真偽値: `Is`/`Has`/`Can` プレフィックス (例: `IsGhosttyRunning`)
- 定数: `CamelCase` (Go 慣例に従い大文字スネークケースは使わない)
- 関数名は動詞始まり (例: `FindGhosttyPID`, `GetProcessCwd`)

### エラーハンドリング
- `fmt.Errorf("文脈: %w", err)` でラップし、文脈情報を付与する
- ユーザー向けメッセージは日本語で `os.Stderr` に出力
- cobra コマンドの `RunE` で error を返す（cobra がエラー表示を担当）
- 致命的でないエラー（ウィンドウタイトル取得失敗等）は警告のみで続行

### CGo (internal/ghostty/process.go)
- C コードは `process.go` 冒頭のコメントブロック内に記述
- Go 側で C のポインタを直接操作する場合は `unsafe` を最小限に使用
- macOS API 定数は Go の const で定義 (`ctlKern`, `kernProcargs2`)

### テスト方針
- テストファイルは `_test.go` サフィックス
- `t.TempDir()` でテスト用ディレクトリを作成（自動クリーンアップ）
- CGo を含むパッケージ (`internal/ghostty`) のテストは実機依存のため、モック可能な設計を維持
- セッションストアのテストは `internal/session/store_test.go` に集約

### 入出力と永続化
- JSON 保存は atomic write (テンポラリファイル → `os.Rename`)
- ディレクトリ作成は `os.MkdirAll` で再帰的に作成
- `XDG_CONFIG_HOME` 環境変数を尊重

## CLI 仕様
| コマンド | 説明 | 引数 |
|---------|------|------|
| `ghs save <name>` | 現在のセッションを保存（上書き可） | セッション名（必須） |
| `ghs load <name>` | セッションを復元 | セッション名（必須） |
| `ghs ls` | 保存済みセッション一覧 | なし |
| `ghs delete <name>` | セッション削除 | セッション名（必須） |
| `ghs help` | ヘルプ表示 | なし |
| `ghs --version` | バージョン表示 | なし |

## 技術的制約
- Ghostty にセッション情報取得の公式 API は存在しない
- スプリットの方向（水平/垂直）は取得・保存できない
- 復元は AppleScript (System Events) のキーストローク送信で実行
- Ghostty のデフォルトキーバインドに依存
- アクセシビリティ権限が必要（`ghs load` 時）
- ウィンドウとペインの対応付けは推定ベース

## 安全ガイドライン
- ユーザー環境のファイル削除/上書きは慎重に行う
- 破壊的操作（delete 等）は明示的な引数が必要
- セキュアな情報をログに出力しない

## 変更時のチェックリスト
- [ ] `make build` が通ること
- [ ] `make test` が通ること
- [ ] `make vet` が通ること
- [ ] CLI の仕様に矛盾がないか
- [ ] エラーメッセージが適切か
- [ ] README.md が更新されているか
