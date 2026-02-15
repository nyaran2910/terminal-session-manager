package session

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nyaran/ghs/internal/config"
)

const sessionFileExt = ".json"

// Store はセッションの永続化を担当する
type Store struct {
	dir string
}

// NewStore は新しい Store を作成する
// dir が空の場合はデフォルトのセッションディレクトリを使用する
func NewStore(dir string) (*Store, error) {
	if dir == "" {
		d, err := config.EnsureSessionsDir()
		if err != nil {
			return nil, fmt.Errorf("セッションディレクトリの作成に失敗: %w", err)
		}
		dir = d
	}
	return &Store{dir: dir}, nil
}

// Save はセッションを JSON ファイルに保存する（同名は上書き）
func (s *Store) Save(session *Session) error {
	now := time.Now()

	// 既存セッションの場合は作成日時を維持
	existing, err := s.Load(session.Name)
	if err == nil && existing != nil {
		session.CreatedAt = existing.CreatedAt
	} else if err != nil && !strings.Contains(err.Error(), "見つかりません") {
		return fmt.Errorf("既存セッションの読み込みに失敗: %w", err)
	} else {
		session.CreatedAt = now
	}
	session.UpdatedAt = now

	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return fmt.Errorf("セッションのシリアライズに失敗: %w", err)
	}

	filePath := s.sessionFilePath(session.Name)

	// Atomic write: テンポラリファイルに書き込み → rename
	tmpFile := filePath + ".tmp"
	if err := os.WriteFile(tmpFile, data, 0o644); err != nil {
		return fmt.Errorf("テンポラリファイルの書き込みに失敗: %w", err)
	}
	if err := os.Rename(tmpFile, filePath); err != nil {
		// テンポラリファイルのクリーンアップ
		os.Remove(tmpFile)
		return fmt.Errorf("セッションファイルの保存に失敗: %w", err)
	}

	return nil
}

// Load はセッション名を指定して読み込む
func (s *Store) Load(name string) (*Session, error) {
	filePath := s.sessionFilePath(name)

	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("セッション '%s' が見つかりません", name)
		}
		return nil, fmt.Errorf("セッションファイルの読み込みに失敗: %w", err)
	}

	var session Session
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, fmt.Errorf("セッションファイルのパースに失敗: %w", err)
	}

	return &session, nil
}

// List は保存されている全セッションを返す
func (s *Store) List() ([]Session, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("セッションディレクトリの読み込みに失敗: %w", err)
	}

	var sessions []Session
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), sessionFileExt) {
			continue
		}

		name := strings.TrimSuffix(entry.Name(), sessionFileExt)
		session, err := s.Load(name)
		if err != nil {
			// 壊れたファイルはスキップ
			continue
		}
		sessions = append(sessions, *session)
	}

	return sessions, nil
}

// Delete はセッションを削除する
func (s *Store) Delete(name string) error {
	filePath := s.sessionFilePath(name)

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return fmt.Errorf("セッション '%s' が見つかりません", name)
	}

	if err := os.Remove(filePath); err != nil {
		return fmt.Errorf("セッションの削除に失敗: %w", err)
	}

	return nil
}

// Exists はセッションが存在するかを返す
func (s *Store) Exists(name string) bool {
	filePath := s.sessionFilePath(name)
	_, err := os.Stat(filePath)
	return err == nil
}

func (s *Store) sessionFilePath(name string) string {
	return filepath.Join(s.dir, name+sessionFileExt)
}
