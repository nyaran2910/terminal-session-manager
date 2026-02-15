package session

import "time"

// Pane はターミナルの1つのペインの情報を表す
type Pane struct {
	// Cwd はペインの作業ディレクトリ
	Cwd string `json:"cwd"`
	// Command はペインで実行中のフォアグラウンドプロセスのコマンド名（シェルのみの場合は空）
	Command string `json:"command,omitempty"`
	// Args はコマンドの引数
	Args []string `json:"args,omitempty"`
}

// Window はターミナルの1つのウィンドウの情報を表す
type Window struct {
	// Title はウィンドウのタイトル
	Title string `json:"title"`
	// Panes はウィンドウ内のペイン一覧
	Panes []Pane `json:"panes"`
}

// Session はセッション全体の情報を表す
type Session struct {
	// Name はセッション名
	Name string `json:"name"`
	// CreatedAt はセッション作成日時
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt はセッション更新日時
	UpdatedAt time.Time `json:"updated_at"`
	// Windows はウィンドウ一覧
	Windows []Window `json:"windows"`
}

// PaneCount はセッション内の全ペイン数を返す
func (s *Session) PaneCount() int {
	count := 0
	for _, w := range s.Windows {
		count += len(w.Panes)
	}
	return count
}
