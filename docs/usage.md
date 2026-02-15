# ghs の使い方ガイド

## インストール

```bash
# プロジェクトディレクトリで
make build

# バイナリを PATH に配置
sudo cp bin/ghs /usr/local/bin/
# または
make install  # go install でインストール
```

## 基本的な使い方

### 1. セッション保存

現在の Ghostty で開いているウィンドウ・ペイン・ディレクトリ・実行中プロセスを保存します。

```bash
ghs save myproject
```

**保存される情報:**
- ウィンドウ数とタイトル
- 各ペインの作業ディレクトリ（cwd）
- 各ペインで実行中のコマンド（例: `nvim`, `htop` 等）

**保存先:** `~/.config/ghs/sessions/myproject.json`

### 2. セッション一覧

保存済みのセッションを確認します。

```bash
ghs ls
```

**出力例:**
```
名前            ウィンドウ数  ペイン数  更新日時
----            ----------  ------  --------
myproject       2           4       2026-02-15 10:30:15
frontend-work   1           2       2026-02-14 15:20:00
```

### 3. セッション復元

保存したセッションを Ghostty で復元します。

```bash
ghs load myproject
```

**復元される内容:**
- ウィンドウが作成される（`Cmd+N`）
- ペインがスプリットで作成される（`Cmd+D`）
- 各ペインで `cd <directory>` が実行される
- 保存されていたコマンドが再実行される

**注意:**
- System Events のアクセシビリティ権限が必要です
- システム設定 > プライバシーとセキュリティ > アクセシビリティ から、実行元のターミナルアプリ（例: Ghostty 自体）に権限を付与してください

### 4. セッション削除

不要になったセッションを削除します。

```bash
ghs delete myproject
```

### 5. ヘルプ

```bash
ghs help         # 全コマンドのヘルプ
ghs save --help  # save コマンドの詳細ヘルプ
ghs --version    # バージョン表示
```

## 実用例

### ケース1: プロジェクト作業環境の復元

```bash
# プロジェクト作業中のセッションを保存
ghs save webapp-dev

# 翌日、作業を再開
ghs load webapp-dev
# → 各ペインで自動的にディレクトリに移動し、エディタやサーバーが起動
```

### ケース2: 複数プロジェクトの切り替え

```bash
# 保存済みセッション一覧
ghs ls

# フロントエンド作業に切り替え
ghs load frontend

# バックエンド作業に切り替え
ghs load backend
```

### ケース3: チーム共有

セッションファイル（`~/.config/ghs/sessions/*.json`）を Git で共有できます。

```bash
# セッションファイルをプロジェクトリポジトリにコピー
cp ~/.config/ghs/sessions/myproject.json ~/project/.ghs-session.json

# チームメンバーが使用
cp ~/project/.ghs-session.json ~/.config/ghs/sessions/myproject.json
ghs load myproject
```

## セッションファイルの形式

JSON 形式で保存されます。手動編集も可能です。

```json
{
  "name": "myproject",
  "created_at": "2026-02-15T10:30:00Z",
  "updated_at": "2026-02-15T10:30:00Z",
  "windows": [
    {
      "title": "nvim",
      "panes": [
        {
          "cwd": "/Users/you/project",
          "command": "nvim",
          "args": ["main.go"]
        },
        {
          "cwd": "/Users/you/project",
          "command": "",
          "args": []
        }
      ]
    }
  ]
}
```

**フィールド説明:**
- `name`: セッション名
- `windows`: ウィンドウの配列
  - `title`: ウィンドウタイトル
  - `panes`: ペインの配列
    - `cwd`: 作業ディレクトリ
    - `command`: 実行するコマンド（空 = シェルのみ）
    - `args`: コマンドの引数

## トラブルシューティング

### `ghs save` で「シェルプロセスが見つかりません」

現在のところ、Ghostty のプロセスツリー構造が複雑で検出に失敗する場合があります。その場合は：

1. **手動でセッションファイルを作成**:
   ```bash
   cat > ~/.config/ghs/sessions/mysession.json << 'EOF'
   {
     "name": "mysession",
     "created_at": "2026-02-15T10:00:00Z",
     "updated_at": "2026-02-15T10:00:00Z",
     "windows": [
       {
         "title": "Work",
         "panes": [
           {"cwd": "/your/project/path"}
         ]
       }
     ]
   }
   EOF
   ```

2. `ghs load mysession` で復元は動作します

### アクセシビリティ権限エラー

`ghs load` 実行時に権限エラーが出る場合：

1. **システム設定** を開く
2. **プライバシーとセキュリティ** → **アクセシビリティ**
3. 実行元のターミナルアプリ（Ghostty 等）を追加
4. 権限を付与後、再実行

### 復元がうまく動かない

- Ghostty のキーバインドを変更している場合、デフォルト設定に依存する復元が失敗します
- 復元時のタイミング問題がある場合、`internal/ghostty/restore.go` の `DefaultDelay` 定数を調整してください（デフォルト: 0.5秒）

## 制約事項

- **macOS 専用**: Linux/Windows では動作しません
- **スプリット方向不明**: 水平/垂直の区別は保存できません（Ghostty API の制約）
- **キーバインド依存**: Ghostty のデフォルトキーバインド前提です
- **プロセス状態**: エディタの開いているファイルやバッファ等、内部状態は復元されません
- **ウィンドウ-ペイン対応**: 正確な対応付けは困難なため、推定ベースです

## 次のステップ

- `ghs save` でよく使う環境を保存してみましょう
- `ghs ls` で一覧を確認
- `ghs load` で復元を試してみましょう

フィードバックや改善提案があれば、GitHub Issues でお知らせください！
