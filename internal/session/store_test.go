package session

import (
	"os"
	"testing"
	"time"
)

func setupTestStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	store, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore に失敗: %v", err)
	}
	return store
}

func createTestSession(name string) *Session {
	return &Session{
		Name: name,
		Windows: []Window{
			{
				Title: "test-window",
				Panes: []Pane{
					{Cwd: "/home/user/project", Command: "nvim", Args: []string{"main.go"}},
					{Cwd: "/home/user/project/frontend"},
				},
			},
		},
	}
}

func TestSaveAndLoad(t *testing.T) {
	store := setupTestStore(t)
	session := createTestSession("test-session")

	// Save
	if err := store.Save(session); err != nil {
		t.Fatalf("Save に失敗: %v", err)
	}

	// Load
	loaded, err := store.Load("test-session")
	if err != nil {
		t.Fatalf("Load に失敗: %v", err)
	}

	if loaded.Name != "test-session" {
		t.Errorf("Name: got %q, want %q", loaded.Name, "test-session")
	}
	if len(loaded.Windows) != 1 {
		t.Fatalf("Windows 数: got %d, want 1", len(loaded.Windows))
	}
	if len(loaded.Windows[0].Panes) != 2 {
		t.Fatalf("Panes 数: got %d, want 2", len(loaded.Windows[0].Panes))
	}
	if loaded.Windows[0].Panes[0].Cwd != "/home/user/project" {
		t.Errorf("Pane[0].Cwd: got %q, want %q", loaded.Windows[0].Panes[0].Cwd, "/home/user/project")
	}
	if loaded.Windows[0].Panes[0].Command != "nvim" {
		t.Errorf("Pane[0].Command: got %q, want %q", loaded.Windows[0].Panes[0].Command, "nvim")
	}
	if loaded.CreatedAt.IsZero() {
		t.Error("CreatedAt がゼロ値")
	}
	if loaded.UpdatedAt.IsZero() {
		t.Error("UpdatedAt がゼロ値")
	}
}

func TestSaveOverwrite(t *testing.T) {
	store := setupTestStore(t)
	session := createTestSession("overwrite-test")

	// 初回保存
	if err := store.Save(session); err != nil {
		t.Fatalf("初回 Save に失敗: %v", err)
	}
	first, _ := store.Load("overwrite-test")
	firstCreated := first.CreatedAt

	time.Sleep(10 * time.Millisecond)

	// 上書き保存
	session.Windows[0].Title = "updated-window"
	if err := store.Save(session); err != nil {
		t.Fatalf("上書き Save に失敗: %v", err)
	}
	second, _ := store.Load("overwrite-test")

	// CreatedAt は維持される
	if !second.CreatedAt.Equal(firstCreated) {
		t.Errorf("CreatedAt が変わった: got %v, want %v", second.CreatedAt, firstCreated)
	}
	// UpdatedAt は更新される
	if !second.UpdatedAt.After(first.UpdatedAt) {
		t.Error("UpdatedAt が更新されていない")
	}
	// タイトルが更新されている
	if second.Windows[0].Title != "updated-window" {
		t.Errorf("Title: got %q, want %q", second.Windows[0].Title, "updated-window")
	}
}

func TestLoadNotFound(t *testing.T) {
	store := setupTestStore(t)

	_, err := store.Load("nonexistent")
	if err == nil {
		t.Error("存在しないセッションの Load でエラーが返らない")
	}
}

func TestList(t *testing.T) {
	store := setupTestStore(t)

	// 空の一覧
	sessions, err := store.List()
	if err != nil {
		t.Fatalf("空の List に失敗: %v", err)
	}
	if len(sessions) != 0 {
		t.Errorf("空の List: got %d, want 0", len(sessions))
	}

	// 複数セッション保存
	for _, name := range []string{"alpha", "beta", "gamma"} {
		s := createTestSession(name)
		if err := store.Save(s); err != nil {
			t.Fatalf("Save '%s' に失敗: %v", name, err)
		}
	}

	sessions, err = store.List()
	if err != nil {
		t.Fatalf("List に失敗: %v", err)
	}
	if len(sessions) != 3 {
		t.Errorf("List 数: got %d, want 3", len(sessions))
	}
}

func TestDelete(t *testing.T) {
	store := setupTestStore(t)
	session := createTestSession("delete-test")

	if err := store.Save(session); err != nil {
		t.Fatalf("Save に失敗: %v", err)
	}

	// 削除
	if err := store.Delete("delete-test"); err != nil {
		t.Fatalf("Delete に失敗: %v", err)
	}

	// 削除後は読み込めない
	_, err := store.Load("delete-test")
	if err == nil {
		t.Error("削除後の Load でエラーが返らない")
	}
}

func TestDeleteNotFound(t *testing.T) {
	store := setupTestStore(t)

	err := store.Delete("nonexistent")
	if err == nil {
		t.Error("存在しないセッションの Delete でエラーが返らない")
	}
}

func TestExists(t *testing.T) {
	store := setupTestStore(t)

	if store.Exists("test") {
		t.Error("保存前に Exists が true")
	}

	session := createTestSession("test")
	if err := store.Save(session); err != nil {
		t.Fatalf("Save に失敗: %v", err)
	}

	if !store.Exists("test") {
		t.Error("保存後に Exists が false")
	}
}

func TestPaneCount(t *testing.T) {
	session := &Session{
		Name: "count-test",
		Windows: []Window{
			{Panes: []Pane{{Cwd: "/a"}, {Cwd: "/b"}}},
			{Panes: []Pane{{Cwd: "/c"}}},
		},
	}
	if got := session.PaneCount(); got != 3 {
		t.Errorf("PaneCount: got %d, want 3", got)
	}
}

func TestAtomicWriteCleanup(t *testing.T) {
	store := setupTestStore(t)
	session := createTestSession("atomic-test")

	if err := store.Save(session); err != nil {
		t.Fatalf("Save に失敗: %v", err)
	}

	// テンポラリファイルが残っていないことを確認
	tmpPath := store.sessionFilePath("atomic-test") + ".tmp"
	if _, err := os.Stat(tmpPath); !os.IsNotExist(err) {
		t.Error("テンポラリファイルが残っている")
	}
}
