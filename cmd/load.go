package cmd

import (
	"fmt"
	"os"

	"github.com/nyaran/ghs/internal/ghostty"
	"github.com/nyaran/ghs/internal/session"
	"github.com/spf13/cobra"
)

var loadCmd = &cobra.Command{
	Use:   "load <セッション名>",
	Short: "保存済みセッションを復元する",
	Long:  "指定されたセッションを Ghostty で復元します。ウィンドウ、ペイン、ディレクトリ、プロセスを再構築します。",
	Args:  cobra.ExactArgs(1),
	RunE:  runLoad,
}

func init() {
	rootCmd.AddCommand(loadCmd)
}

func runLoad(cmd *cobra.Command, args []string) error {
	name := args[0]

	store, err := session.NewStore("")
	if err != nil {
		return fmt.Errorf("ストアの初期化に失敗: %w", err)
	}

	sess, err := store.Load(name)
	if err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "セッション '%s' を復元中...（ウィンドウ: %d, ペイン: %d）\n",
		name, len(sess.Windows), sess.PaneCount())
	fmt.Fprintln(os.Stderr, "注意: System Events のアクセシビリティ権限が必要です")

	if err := ghostty.RestoreSession(sess); err != nil {
		return fmt.Errorf("セッションの復元に失敗: %w", err)
	}

	fmt.Fprintf(os.Stderr, "セッション '%s' の復元が完了しました\n", name)
	return nil
}
