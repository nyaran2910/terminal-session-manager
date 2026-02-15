package ghostty

import (
	"fmt"
	"os/exec"
	"strings"
)

// RunAppleScript は AppleScript を実行し、標準出力を返す
func RunAppleScript(script string) (string, error) {
	cmd := exec.Command("osascript")
	cmd.Stdin = strings.NewReader(script)

	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("AppleScript 実行エラー: %s", strings.TrimSpace(string(exitErr.Stderr)))
		}
		return "", fmt.Errorf("AppleScript 実行エラー: %w", err)
	}

	return strings.TrimSpace(string(out)), nil
}

// GetWindowCount は Ghostty のウィンドウ数を取得する
func GetWindowCount() (int, error) {
	script := `
tell application "System Events"
	tell process "Ghostty"
		count of windows
	end tell
end tell
`
	out, err := RunAppleScript(script)
	if err != nil {
		return 0, fmt.Errorf("ウィンドウ数の取得に失敗: %w", err)
	}

	var count int
	if _, err := fmt.Sscanf(out, "%d", &count); err != nil {
		return 0, fmt.Errorf("ウィンドウ数のパースに失敗: %w", err)
	}

	return count, nil
}

// GetWindowTitles は Ghostty の全ウィンドウのタイトルを取得する
func GetWindowTitles() ([]string, error) {
	script := `
tell application "System Events"
	tell process "Ghostty"
		set windowTitles to {}
		repeat with w in windows
			set end of windowTitles to name of w
		end repeat
		set AppleScript's text item delimiters to "|||"
		return windowTitles as text
	end tell
end tell
`
	out, err := RunAppleScript(script)
	if err != nil {
		return nil, fmt.Errorf("ウィンドウタイトルの取得に失敗: %w", err)
	}

	if out == "" {
		return nil, nil
	}

	titles := strings.Split(out, "|||")
	for i, t := range titles {
		titles[i] = strings.TrimSpace(t)
	}

	return titles, nil
}

// IsGhosttyRunning は Ghostty が起動中かどうかを返す
func IsGhosttyRunning() bool {
	script := `
tell application "System Events"
	return (name of processes) contains "Ghostty"
end tell
`
	out, err := RunAppleScript(script)
	if err != nil {
		return false
	}
	return strings.TrimSpace(out) == "true"
}
