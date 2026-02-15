package cmd

import (
	"fmt"
	"os"

	"github.com/nyaran/ghs/internal/ghostty"
	"github.com/nyaran/ghs/internal/session"
	"github.com/spf13/cobra"
)

var saveCmd = &cobra.Command{
	Use:   "save <セッション名>",
	Short: "現在の Ghostty セッションを保存する",
	Long:  "現在の Ghostty で開いているウィンドウ、ペイン、ディレクトリ、実行中プロセスを保存します。同名のセッションは上書きされます。",
	Args:  cobra.ExactArgs(1),
	RunE:  runSave,
}

func init() {
	rootCmd.AddCommand(saveCmd)
}

func runSave(cmd *cobra.Command, args []string) error {
	name := args[0]

	// Ghostty の PID を取得
	ghosttyPID, err := ghostty.FindGhosttyPID()
	if err != nil {
		return fmt.Errorf("Ghostty が起動していません: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Ghostty (PID: %d) のセッション情報を収集中...\n", ghosttyPID)

	// シェルプロセスを検出
	shells, err := ghostty.FindShellProcesses(ghosttyPID)
	if err != nil {
		return fmt.Errorf("シェルプロセスの検出に失敗: %w", err)
	}

	if len(shells) == 0 {
		return fmt.Errorf("Ghostty 内にシェルプロセスが見つかりません")
	}

	// ウィンドウタイトルを取得
	windowTitles, err := ghostty.GetWindowTitles()
	if err != nil {
		// ウィンドウタイトル取得失敗時はデフォルト値を使用
		fmt.Fprintf(os.Stderr, "警告: ウィンドウタイトルの取得に失敗しました: %v\n", err)
	}

	// セッションデータを構築
	sess := buildSession(name, shells, windowTitles)

	// 保存
	store, err := session.NewStore("")
	if err != nil {
		return fmt.Errorf("ストアの初期化に失敗: %w", err)
	}

	if store.Exists(name) {
		fmt.Fprintf(os.Stderr, "既存のセッション '%s' を上書きします\n", name)
	}

	if err := store.Save(sess); err != nil {
		return fmt.Errorf("セッションの保存に失敗: %w", err)
	}

	fmt.Fprintf(os.Stderr, "セッション '%s' を保存しました（ウィンドウ: %d, ペイン: %d）\n",
		name, len(sess.Windows), sess.PaneCount())

	return nil
}

func buildSession(name string, shells []ghostty.ProcessInfo, windowTitles []string) *session.Session {
	// 現時点ではウィンドウとペインの正確な対応付けが困難なため、
	// ウィンドウ数に応じてペインを分配する
	windowCount := len(windowTitles)
	if windowCount == 0 {
		windowCount = 1
	}

	var windows []session.Window

	if windowCount == 1 {
		// ウィンドウが1つの場合、全ペインをそのウィンドウに所属させる
		title := "Ghostty"
		if len(windowTitles) > 0 {
			title = windowTitles[0]
		}
		window := session.Window{
			Title: title,
			Panes: buildPanes(shells),
		}
		windows = append(windows, window)
	} else {
		// 複数ウィンドウの場合、ペインを均等に分配
		panesPerWindow := len(shells) / windowCount
		remainder := len(shells) % windowCount

		shellIdx := 0
		for i := 0; i < windowCount; i++ {
			count := panesPerWindow
			if i < remainder {
				count++
			}

			title := fmt.Sprintf("Window %d", i+1)
			if i < len(windowTitles) {
				title = windowTitles[i]
			}

			var windowShells []ghostty.ProcessInfo
			for j := 0; j < count && shellIdx < len(shells); j++ {
				windowShells = append(windowShells, shells[shellIdx])
				shellIdx++
			}

			window := session.Window{
				Title: title,
				Panes: buildPanes(windowShells),
			}
			windows = append(windows, window)
		}
	}

	return &session.Session{
		Name:    name,
		Windows: windows,
	}
}

func buildPanes(shells []ghostty.ProcessInfo) []session.Pane {
	var panes []session.Pane
	for _, shell := range shells {
		pane := session.Pane{
			Cwd: shell.Cwd,
		}

		// シェルの子プロセス（フォアグラウンドプロセス）を検出
		fg, err := ghostty.FindForegroundProcess(shell.PID)
		if err == nil && fg != nil {
			pane.Command = fg.Command
			pane.Args = fg.Args
		}

		panes = append(panes, pane)
	}
	return panes
}
