package ghostty

import (
	"fmt"
	"strings"
	"time"

	"github.com/nyaran/ghs/internal/session"
)

// DefaultDelay はキーストローク間のデフォルト遅延（秒）
const DefaultDelay = 0.5

// RestoreSession はセッションを Ghostty で復元する
func RestoreSession(sess *session.Session) error {
	// Ghostty が起動していなければ起動
	if !IsGhosttyRunning() {
		if _, err := RunAppleScript(`tell application "Ghostty" to activate`); err != nil {
			return fmt.Errorf("Ghostty の起動に失敗: %w", err)
		}
		// 起動を待つ
		time.Sleep(2 * time.Second)
	} else {
		// Ghostty をフォアグラウンドに
		if _, err := RunAppleScript(`tell application "Ghostty" to activate`); err != nil {
			return fmt.Errorf("Ghostty のアクティベートに失敗: %w", err)
		}
		time.Sleep(500 * time.Millisecond)
	}

	for winIdx, window := range sess.Windows {
		if winIdx > 0 {
			// 2番目以降のウィンドウは新規作成
			if err := sendKeystroke("n", "command down"); err != nil {
				return fmt.Errorf("ウィンドウ %d の作成に失敗: %w", winIdx+1, err)
			}
			time.Sleep(time.Duration(DefaultDelay*1000) * time.Millisecond)
		}

		for paneIdx, pane := range window.Panes {
			if paneIdx > 0 {
				// 2番目以降のペインはスプリットで作成
				if err := sendKeystroke("d", "command down"); err != nil {
					return fmt.Errorf("ペイン %d の作成に失敗: %w", paneIdx+1, err)
				}
				time.Sleep(time.Duration(DefaultDelay*1000) * time.Millisecond)
			}

			// cd コマンドを送信
			if pane.Cwd != "" {
				cdCmd := fmt.Sprintf("cd %s", shellEscape(pane.Cwd))
				if err := typeTextAndEnter(cdCmd); err != nil {
					return fmt.Errorf("ディレクトリ移動に失敗: %w", err)
				}
				time.Sleep(300 * time.Millisecond)
			}

			// コマンドを送信
			if pane.Command != "" {
				fullCmd := shellJoin(pane.Command, pane.Args)
				if err := typeTextAndEnter(fullCmd); err != nil {
					return fmt.Errorf("コマンド実行に失敗: %w", err)
				}
				time.Sleep(300 * time.Millisecond)
			}
		}
	}

	return nil
}

// sendKeystroke はキーストロークを送信する
func sendKeystroke(key string, modifiers string) error {
	script := fmt.Sprintf(`
tell application "System Events"
	tell process "Ghostty"
		keystroke "%s" using %s
	end tell
end tell
`, key, modifiers)

	_, err := RunAppleScript(script)
	return err
}

// typeTextAndEnter はテキストを入力して Enter を押す
func typeTextAndEnter(text string) error {
	escapedText := escapeAppleScriptString(text)
	script := fmt.Sprintf(`
tell application "System Events"
	tell process "Ghostty"
		keystroke "%s"
		delay 0.1
		key code 36
	end tell
end tell
`, escapedText)

	_, err := RunAppleScript(script)
	return err
}

// shellEscape はシェルコマンドで使う文字列をエスケープする
func shellEscape(s string) string {
	// スペースや特殊文字を含む場合はクォートで囲む
	if strings.ContainsAny(s, " \t'\"\\$`!#&|;(){}[]<>?*~") {
		return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
	}
	return s
}

func shellJoin(command string, args []string) string {
	parts := []string{shellEscape(command)}
	for _, arg := range args {
		parts = append(parts, shellEscape(arg))
	}
	return strings.Join(parts, " ")
}

func escapeAppleScriptString(text string) string {
	replacer := strings.NewReplacer(
		"\\", "\\\\",
		"\"", "\\\"",
		"\n", "\\n",
		"\r", "\\r",
		"\t", "\\t",
	)
	return replacer.Replace(text)
}
