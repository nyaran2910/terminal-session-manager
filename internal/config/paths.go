package config

import (
	"os"
	"path/filepath"
)

const (
	// AppName はアプリケーション名
	AppName = "ghs"
	// SessionsDirName はセッション保存ディレクトリ名
	SessionsDirName = "sessions"
)

// ConfigDir は設定ディレクトリのパスを返す（~/.config/ghs）
func ConfigDir() (string, error) {
	configHome := os.Getenv("XDG_CONFIG_HOME")
	if configHome == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		configHome = filepath.Join(home, ".config")
	}
	return filepath.Join(configHome, AppName), nil
}

// SessionsDir はセッション保存ディレクトリのパスを返す（~/.config/ghs/sessions）
func SessionsDir() (string, error) {
	configDir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(configDir, SessionsDirName), nil
}

// EnsureSessionsDir はセッション保存ディレクトリが存在しなければ作成する
func EnsureSessionsDir() (string, error) {
	dir, err := SessionsDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}
